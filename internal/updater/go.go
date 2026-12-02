package updater

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/scottlz0310/dsx/internal/config"
	"github.com/scottlz0310/dsx/internal/selfupdate"
)

// maxGoLatestConcurrency は Go モジュールの最新バージョン確認を並列実行する際の上限数です。
const maxGoLatestConcurrency = 4

// goTargetsEmptyMessage は go.targets が未設定の際に Check / Update が返すメッセージです。
// 単一の定数で管理することで文言の不整合を防ぎます。
const goTargetsEmptyMessage = "Go updater の targets は未設定です。\n" +
	"$GOBIN / $GOPATH/bin に既存の Go バイナリがある場合は `dsx sys discover` で go.targets 候補を確認できます。"

// GoUpdater は Go ツール (go install) の更新を管理します。
// go install コマンドでインストールしたバイナリを最新版に更新します。
type GoUpdater struct {
	// targets は更新対象のパッケージパス一覧
	// 例: ["golang.org/x/tools/gopls@latest", "github.com/golangci/golangci-lint/cmd/golangci-lint@latest"]
	targets []string

	// disableMajor が true の場合、SIV のメジャーバージョンアップ（/v2, /v3 等）を自動探索しません。
	// Go のゼロ値でも既定の「メジャーバージョンアップ有効」を保つため反転フラグで保持します。
	disableMajor bool

	discoverGoBinaries  func(context.Context) (*DiscoverResult, error)
	latestModuleVersion func(context.Context, string) (string, error)
	installGoTarget     func(context.Context, string) error
	selfUpdateCheck     func(context.Context, string) (*selfupdate.Info, error)
	currentVersion      string
}

// 起動時にレジストリに登録
func init() {
	Register(&GoUpdater{})
}

func (g *GoUpdater) Name() string {
	return config.SysManagerGo
}

func (g *GoUpdater) DisplayName() string {
	return "Go ツール (go install)"
}

func (g *GoUpdater) IsAvailable() bool {
	_, err := exec.LookPath("go")
	return err == nil
}

func (g *GoUpdater) allowMajor() bool {
	return !g.disableMajor
}

func (g *GoUpdater) Configure(cfg config.ManagerConfig) error {
	// シングルトン再利用時に前回の設定が残らないよう既定値へリセットする
	g.disableMajor = false

	if cfg == nil {
		return nil
	}

	// targets の設定を読み込む
	if targets, ok := cfg[config.GoConfigKeyTargets]; ok {
		switch v := targets.(type) {
		case []interface{}:
			g.targets = make([]string, 0, len(v))

			for _, item := range v {
				if s, ok := item.(string); ok {
					g.targets = append(g.targets, s)
				}
			}
		case []string:
			g.targets = v
		}
	}

	// allow_major の設定を読み込む
	if rawAllowMajor, ok := cfg[config.GoConfigKeyAllowMajor]; ok {
		allowMajor, ok := rawAllowMajor.(bool)
		if !ok {
			return fmt.Errorf(
				"sys.managers.%s.%s は真偽値（true/false）で指定してください（指定値: %T）",
				config.SysManagerGo,
				config.GoConfigKeyAllowMajor,
				rawAllowMajor,
			)
		}

		g.disableMajor = !allowMajor
	}

	return nil
}

func (g *GoUpdater) Check(ctx context.Context) (*CheckResult, error) {
	if len(g.targets) == 0 {
		return &CheckResult{
			Message: goTargetsEmptyMessage,
		}, nil
	}

	plan, err := g.planGoTargets(ctx, g.currentVersion)
	if err != nil {
		return nil, err
	}

	packages := planPackages(plan.installTargets())

	return &CheckResult{
		AvailableUpdates: len(packages),
		Packages:         packages,
		Message:          plan.checkMessage(),
	}, nil
}

func (g *GoUpdater) Update(ctx context.Context, opts UpdateOptions) (*UpdateResult, error) {
	result := &UpdateResult{}

	if len(g.targets) == 0 {
		result.Message = goTargetsEmptyMessage
		return result, nil
	}

	currentVersion := strings.TrimSpace(opts.CurrentVersion)
	if currentVersion == "" {
		currentVersion = g.currentVersion
	}

	plan, err := g.planGoTargets(ctx, currentVersion)
	if err != nil {
		return nil, err
	}

	if opts.DryRun {
		result.Packages = planPackages(plan.installTargets())
		result.Message = plan.dryRunMessage()

		return result, nil
	}

	// 各ツールを順番に更新
	for _, target := range plan.installTargets() {
		toolName := target.ToolName
		pkg := target.InstallTarget

		fmt.Printf("  📦 %s をインストール中...\n", toolName)

		if err := g.runGoInstall(ctx, pkg); err != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, fmt.Errorf("%s: %w", toolName, err))

			continue
		}

		result.UpdatedCount++
		result.Packages = append(result.Packages, target.PackageInfo())
	}

	if result.FailedCount > 0 {
		result.Message = fmt.Sprintf("%d 件更新、%d 件失敗", result.UpdatedCount, result.FailedCount)
	} else {
		result.Message = plan.updateMessage(result.UpdatedCount)
	}

	return result, nil
}

// ConfigureRuntimeVersion は実行中 dsx のバージョンを Go updater に渡します。
func (g *GoUpdater) ConfigureRuntimeVersion(currentVersion string) {
	g.currentVersion = currentVersion
}

type goTargetAction string

const (
	goTargetInstallUpdate  goTargetAction = "install_update"
	goTargetInstallUnknown goTargetAction = "install_unknown"
	goTargetInstallPinned  goTargetAction = "install_pinned"
	goTargetSkipLatest     goTargetAction = "skip_latest"
	goTargetSkipSelf       goTargetAction = "skip_self"
)

type parsedGoTarget struct {
	Raw           string
	PackagePath   string
	Version       string
	InstallTarget string
	CompareLatest bool
}

type goTargetDecision struct {
	RawTarget      string
	PackagePath    string
	InstallTarget  string
	ToolName       string
	CurrentVersion string
	LatestVersion  string
	Reason         string
	Action         goTargetAction
}

type goUpdatePlan struct {
	Decisions        []*goTargetDecision
	DiscoveryWarning string
}

type goListModuleJSON struct {
	Version string `json:"Version"`
}

type resolvedModuleLatest struct {
	ModulePath string
	Major      int
	Version    string
	Err        error
}

type goBinaryIndex struct {
	byPackage    map[string]*GoBinaryInfo
	byNormalized map[string]*GoBinaryInfo
}

func (idx *goBinaryIndex) find(packagePath string) (*GoBinaryInfo, bool) {
	if idx == nil {
		return nil, false
	}

	if info, ok := idx.byPackage[packagePath]; ok {
		return info, true
	}

	normalized := NormalizeGoPackagePath(packagePath)
	if normalized == "" {
		return nil, false
	}

	info, ok := idx.byNormalized[normalized]

	return info, ok
}

func (g *GoUpdater) planGoTargets(ctx context.Context, currentVersion string) (*goUpdatePlan, error) {
	targets := make([]parsedGoTarget, 0, len(g.targets))
	for _, rawTarget := range g.targets {
		target, err := parseGoTarget(rawTarget)
		if err != nil {
			return nil, err
		}

		targets = append(targets, target)
	}

	discovered, discoveryWarning, err := g.discoverInstalledGoBinaries(ctx)
	if err != nil {
		return nil, err
	}

	installedIndex := buildGoBinaryIndex(discovered)

	latestCache, err := g.prefetchLatestModules(ctx, targets, installedIndex)
	if err != nil {
		return nil, err
	}

	plan := &goUpdatePlan{DiscoveryWarning: discoveryWarning}

	for _, target := range targets {
		decision, err := g.planGoTarget(ctx, target, installedIndex, latestCache, currentVersion)
		if err != nil {
			return nil, err
		}

		plan.Decisions = append(plan.Decisions, decision)
	}

	return plan, nil
}

func (g *GoUpdater) prefetchLatestModules(
	ctx context.Context,
	targets []parsedGoTarget,
	installedIndex *goBinaryIndex,
) (map[string]resolvedModuleLatest, error) {
	uniqueModules := collectUniqueGoModules(targets, installedIndex)
	if len(uniqueModules) == 0 {
		return make(map[string]resolvedModuleLatest), nil
	}

	// 1 件のみの場合は goroutine を起動せず同期実行する
	if len(uniqueModules) == 1 {
		mod := uniqueModules[0]

		resolved := g.resolveLatestModule(ctx, mod)
		if isContextError(resolved.Err) {
			return nil, resolved.Err
		}

		return map[string]resolvedModuleLatest{mod: resolved}, nil
	}

	return g.resolveModulesConcurrently(ctx, uniqueModules)
}

func collectUniqueGoModules(targets []parsedGoTarget, installedIndex *goBinaryIndex) []string {
	uniqueModules := make([]string, 0, len(targets))
	seen := make(map[string]struct{}, len(targets))

	for _, target := range targets {
		if isDSXSelfPackage(target.PackagePath) || !target.CompareLatest {
			continue
		}

		info, ok := installedIndex.find(target.PackagePath)
		if !ok || info.ModulePath == "" || info.InstalledVersion == "" || info.InstalledVersion == selfupdate.DevelVersion {
			continue
		}

		if _, exists := seen[info.ModulePath]; exists {
			continue
		}

		seen[info.ModulePath] = struct{}{}
		uniqueModules = append(uniqueModules, info.ModulePath)
	}

	return uniqueModules
}

func (g *GoUpdater) resolveModulesConcurrently(ctx context.Context, uniqueModules []string) (map[string]resolvedModuleLatest, error) {
	results := make(map[string]resolvedModuleLatest, len(uniqueModules))
	sem := make(chan struct{}, maxGoLatestConcurrency)

	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		ctxErr error
	)

	recordCtxErr := func(err error) {
		mu.Lock()
		if ctxErr == nil {
			ctxErr = err
		}
		mu.Unlock()
	}

	for _, mod := range uniqueModules {
		wg.Add(1)

		go func(modulePath string) {
			defer wg.Done()

			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				recordCtxErr(ctx.Err())

				return
			}

			resolved := g.resolveLatestModule(ctx, modulePath)
			if isContextError(resolved.Err) {
				recordCtxErr(resolved.Err)

				return
			}

			mu.Lock()
			results[modulePath] = resolved
			mu.Unlock()
		}(mod)
	}

	wg.Wait()

	if ctxErr != nil {
		return nil, ctxErr
	}

	return results, nil
}

func isContextError(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func (g *GoUpdater) resolveLatestModule(ctx context.Context, modulePath string) resolvedModuleLatest {
	baseModule, currentMajor := splitModuleMajor(modulePath)

	version, err := g.getLatestModuleVersion(ctx, modulePath)
	if err != nil {
		return resolvedModuleLatest{
			ModulePath: modulePath,
			Major:      currentMajor,
			Err:        err,
		}
	}

	resolved := resolvedModuleLatest{
		ModulePath: modulePath,
		Major:      currentMajor,
		Version:    version,
	}

	if version == "" || !g.allowMajor() {
		return resolved
	}

	// 次のメジャーバージョン（v2, v3, ...）が存在するか順次探索する
	startMajor := currentMajor + 1
	if startMajor < 2 {
		startMajor = 2
	}

	for step := 0; step < maxMajorVersionProbeSteps; step++ {
		nextMajor := startMajor + step
		candidateModule := buildModulePathForMajor(baseModule, nextMajor)

		nextVersion, nextErr := g.getLatestModuleVersion(ctx, candidateModule)
		if nextErr != nil {
			if errors.Is(nextErr, context.Canceled) || errors.Is(nextErr, context.DeadlineExceeded) {
				return resolvedModuleLatest{
					ModulePath: candidateModule,
					Major:      nextMajor,
					Err:        nextErr,
				}
			}

			// 存在しないメジャーバージョン等に到達したら探索終了
			break
		}

		if !isStableVersionForMajor(nextVersion, nextMajor) {
			// プレリリース版や空文字の場合は安定版メジャーアップ対象にしない
			break
		}

		resolved.ModulePath = candidateModule
		resolved.Major = nextMajor
		resolved.Version = nextVersion
	}

	return resolved
}

func (g *GoUpdater) planGoTarget(ctx context.Context, target parsedGoTarget, installedIndex *goBinaryIndex, latestCache map[string]resolvedModuleLatest, currentVersion string) (*goTargetDecision, error) {
	if isDSXSelfPackage(target.PackagePath) {
		return g.planDSXSelfTarget(ctx, target, currentVersion)
	}

	if !target.CompareLatest {
		return newPinnedDecision(target), nil
	}

	info, ok := installedIndex.find(target.PackagePath)
	if !ok {
		return newUnknownDecision(target, "対応するバイナリが見つかりません"), nil
	}

	return g.planLatestGoTarget(ctx, target, info, latestCache), nil
}

func (g *GoUpdater) planLatestGoTarget(ctx context.Context, target parsedGoTarget, info *GoBinaryInfo, latestCache map[string]resolvedModuleLatest) *goTargetDecision {
	if info.ModulePath == "" {
		return newUnknownDecision(target, "ModulePath が空です")
	}

	if info.InstalledVersion == "" || info.InstalledVersion == selfupdate.DevelVersion {
		return newUnknownDecision(target, "InstalledVersion が比較不能です")
	}

	latest, ok := latestCache[info.ModulePath]
	if !ok {
		latest = g.resolveLatestModule(ctx, info.ModulePath)
		latestCache[info.ModulePath] = latest
	}

	if latest.Err != nil {
		return newUnknownDecision(target, fmt.Sprintf("latest version の取得に失敗しました: %v", latest.Err))
	}

	if latest.Version == "" {
		return newUnknownDecision(target, "latest version が空です")
	}

	// 実際にインストール対象とするパッケージパスを決定する。
	// 既定はインストール済みバイナリの PackagePath を使うことで、config.yaml が旧メジャーのままでも
	// 既に新しいメジャーを手動導入済みのバイナリをダウングレードしない。
	effectivePkgPath := info.PackagePath
	if latest.ModulePath != info.ModulePath {
		if nextPkg, ok := buildPackagePathForMajor(info.ModulePath, info.PackagePath, latest.Major); ok {
			effectivePkgPath = nextPkg
		}
	}

	effectiveTarget := target
	effectiveTarget.PackagePath = effectivePkgPath
	effectiveTarget.InstallTarget = effectivePkgPath + latestVersionSuffix

	if info.InstalledVersion == latest.Version && info.ModulePath == latest.ModulePath {
		return newLatestSkipDecision(effectiveTarget, info, latest.Version)
	}

	decision := newUpdateDecision(effectiveTarget, info, latest.Version)
	if latest.ModulePath != info.ModulePath {
		decision.Reason = fmt.Sprintf("メジャーバージョンアップがあります (%s -> %s)", info.ModulePath, latest.ModulePath)
	}

	return decision
}

func (g *GoUpdater) discoverInstalledGoBinaries(ctx context.Context) (*DiscoverResult, string, error) {
	discover := g.discoverGoBinaries
	if discover == nil {
		discover = DiscoverGoBinaries
	}

	result, err := discover(ctx)
	if err == nil {
		return result, "", nil
	}

	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return nil, "", err
	}

	return &DiscoverResult{}, fmt.Sprintf("Go バイナリの検出に失敗したため、dsx 本体を除く @latest target は判定不能として扱います: %v", err), nil
}

func buildGoBinaryIndex(result *DiscoverResult) *goBinaryIndex {
	idx := &goBinaryIndex{
		byPackage:    make(map[string]*GoBinaryInfo),
		byNormalized: make(map[string]*GoBinaryInfo),
	}
	if result == nil {
		return idx
	}

	for i := range result.Detected {
		info := &result.Detected[i]
		if info.PackagePath == "" {
			continue
		}

		idx.byPackage[info.PackagePath] = info

		normalized := NormalizeGoPackagePath(info.PackagePath)
		if normalized == "" {
			continue
		}

		existing, exists := idx.byNormalized[normalized]
		if !exists || isNewerMajorBinary(info, existing) {
			idx.byNormalized[normalized] = info
		}
	}

	return idx
}

func isNewerMajorBinary(candidate, existing *GoBinaryInfo) bool {
	candMajor, candOK := extractMajorFromVersion(candidate.InstalledVersion)

	existMajor, existOK := extractMajorFromVersion(existing.InstalledVersion)
	if candOK && existOK {
		return candMajor > existMajor
	}

	_, candModMajor := splitModuleMajor(candidate.ModulePath)
	_, existModMajor := splitModuleMajor(existing.ModulePath)

	return candModMajor > existModMajor
}

func parseGoTarget(raw string) (parsedGoTarget, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return parsedGoTarget{}, fmt.Errorf("go.targets に空の target が含まれています")
	}

	target := parsedGoTarget{
		Raw:           trimmed,
		PackagePath:   trimmed,
		InstallTarget: trimmed + latestVersionSuffix,
		CompareLatest: true,
	}

	if idx := strings.LastIndex(trimmed, "@"); idx >= 0 {
		if idx == 0 || idx == len(trimmed)-1 {
			return parsedGoTarget{}, fmt.Errorf("go.targets に不正な target が含まれています: %q", trimmed)
		}

		target.PackagePath = trimmed[:idx]
		target.Version = trimmed[idx+1:]
		target.InstallTarget = trimmed
		target.CompareLatest = target.Version == "latest"
	}

	return target, nil
}

func isDSXSelfPackage(packagePath string) bool {
	return NormalizeGoPackagePath(packagePath) == NormalizeGoPackagePath(selfupdate.GoInstallPackage)
}

func (g *GoUpdater) planDSXSelfTarget(ctx context.Context, target parsedGoTarget, currentVersion string) (*goTargetDecision, error) {
	decision := &goTargetDecision{
		RawTarget:     target.Raw,
		PackagePath:   target.PackagePath,
		InstallTarget: target.InstallTarget,
		ToolName:      extractToolName(target.PackagePath),
		Action:        goTargetSkipSelf,
		Reason:        "dsx 本体は Go updater では更新しません",
	}

	currentVersion = strings.TrimSpace(currentVersion)
	if currentVersion == "" {
		decision.Reason = "dsx 本体の更新有無を判定できないためスキップしました。必要に応じて `dsx self-update --check` を実行してください"
		return decision, nil
	}

	check := g.selfUpdateCheck
	if check == nil {
		check = func(ctx context.Context, currentVersion string) (*selfupdate.Info, error) {
			return selfupdate.CheckAvailable(ctx, currentVersion, nil)
		}
	}

	info, err := check(ctx, currentVersion)
	if err != nil {
		decision.Reason = fmt.Sprintf("dsx 本体の更新有無を判定できないためスキップしました。必要に応じて `dsx self-update --check` を実行してください: %v", err)
		return decision, nil
	}

	if info == nil {
		decision.CurrentVersion = currentVersion
		decision.Reason = "dsx 本体は最新版、または更新対象外のためスキップしました"
		return decision, nil
	}

	return decision, fmt.Errorf(
		"go updater の対象に dsx 本体が含まれています。dsx 本体は Go updater では更新できません。`dsx self-update` を実行してください: 現在 %s / 最新 %s",
		info.CurrentVersion,
		info.LatestVersion,
	)
}

func newPinnedDecision(target parsedGoTarget) *goTargetDecision {
	return &goTargetDecision{
		RawTarget:     target.Raw,
		PackagePath:   target.PackagePath,
		InstallTarget: target.InstallTarget,
		ToolName:      extractToolName(target.PackagePath),
		LatestVersion: target.Version,
		Reason:        "固定バージョン target のため従来通り実行します",
		Action:        goTargetInstallPinned,
	}
}

func newUnknownDecision(target parsedGoTarget, reason string) *goTargetDecision {
	return &goTargetDecision{
		RawTarget:     target.Raw,
		PackagePath:   target.PackagePath,
		InstallTarget: target.InstallTarget,
		ToolName:      extractToolName(target.PackagePath),
		LatestVersion: latestVersionSuffix,
		Reason:        reason,
		Action:        goTargetInstallUnknown,
	}
}

func newLatestSkipDecision(target parsedGoTarget, info *GoBinaryInfo, latestVersion string) *goTargetDecision {
	return &goTargetDecision{
		RawTarget:      target.Raw,
		PackagePath:    target.PackagePath,
		InstallTarget:  target.InstallTarget,
		ToolName:       extractToolName(target.PackagePath),
		CurrentVersion: info.InstalledVersion,
		LatestVersion:  latestVersion,
		Reason:         "最新版です",
		Action:         goTargetSkipLatest,
	}
}

func newUpdateDecision(target parsedGoTarget, info *GoBinaryInfo, latestVersion string) *goTargetDecision {
	return &goTargetDecision{
		RawTarget:      target.Raw,
		PackagePath:    target.PackagePath,
		InstallTarget:  target.InstallTarget,
		ToolName:       extractToolName(target.PackagePath),
		CurrentVersion: info.InstalledVersion,
		LatestVersion:  latestVersion,
		Reason:         "更新があります",
		Action:         goTargetInstallUpdate,
	}
}

func (g *GoUpdater) getLatestModuleVersion(ctx context.Context, modulePath string) (string, error) {
	run := g.latestModuleVersion
	if run != nil {
		return run(ctx, modulePath)
	}

	output, err := runCommandOutputWithLocaleC(
		ctx,
		"go",
		[]string{"list", "-m", "-json", modulePath + latestVersionSuffix},
		"go list -m -json の実行に失敗: %w",
	)
	if err != nil {
		return "", err
	}

	return parseGoListModuleVersion(output)
}

func parseGoListModuleVersion(output []byte) (string, error) {
	var payload goListModuleJSON
	if err := json.Unmarshal(output, &payload); err != nil {
		return "", fmt.Errorf(
			"go list -m -json の解析に失敗: %w",
			buildCommandOutputErr(err, output),
		)
	}

	return strings.TrimSpace(payload.Version), nil
}

func (g *GoUpdater) runGoInstall(ctx context.Context, target string) error {
	run := g.installGoTarget
	if run != nil {
		return run(ctx, target)
	}

	cmd := exec.CommandContext(ctx, "go", "install", target)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = os.Environ()

	return cmd.Run()
}

func (p *goUpdatePlan) installTargets() []*goTargetDecision {
	targets := make([]*goTargetDecision, 0, len(p.Decisions))

	for i := range p.Decisions {
		decision := p.Decisions[i]
		if decision.shouldInstall() {
			targets = append(targets, decision)
		}
	}

	return targets
}

func (p *goUpdatePlan) count(action goTargetAction) int {
	count := 0
	for i := range p.Decisions {
		decision := p.Decisions[i]
		if decision.Action == action {
			count++
		}
	}

	return count
}

func (p *goUpdatePlan) skippedCount() int {
	return p.count(goTargetSkipLatest) + p.count(goTargetSkipSelf)
}

func (p *goUpdatePlan) unknownOrPinnedCount() int {
	return p.count(goTargetInstallUnknown) + p.count(goTargetInstallPinned)
}

func (p *goUpdatePlan) checkMessage() string {
	installCount := len(p.installTargets())
	if installCount == 0 {
		return p.noInstallMessage()
	}

	return p.summaryMessage(fmt.Sprintf("更新予定: %d 件", installCount))
}

func (p *goUpdatePlan) dryRunMessage() string {
	installCount := len(p.installTargets())
	if installCount == 0 {
		return p.noInstallMessage() + "（DryRunモード）"
	}

	return p.summaryMessage(fmt.Sprintf("更新予定: %d 件", installCount)) + "（DryRunモード）"
}

func (p *goUpdatePlan) updateMessage(updatedCount int) string {
	if updatedCount == 0 && len(p.installTargets()) == 0 {
		return p.noInstallMessage()
	}

	return p.summaryMessage(fmt.Sprintf("更新: %d 件", updatedCount))
}

func (p *goUpdatePlan) noInstallMessage() string {
	if p.skippedCount() > 0 {
		message := fmt.Sprintf("Go ツールの更新対象はありません（スキップ: %d 件）", p.skippedCount())
		if p.DiscoveryWarning != "" {
			message += "\n" + p.DiscoveryWarning
		}

		return message
	}

	if p.DiscoveryWarning != "" {
		return p.DiscoveryWarning
	}

	return "Go ツールの更新対象はありません"
}

func (p *goUpdatePlan) summaryMessage(prefix string) string {
	message := fmt.Sprintf(
		"%s / スキップ: %d 件 / 判定不能または固定バージョン: %d 件",
		prefix,
		p.skippedCount(),
		p.unknownOrPinnedCount(),
	)
	if p.DiscoveryWarning != "" {
		message += "\n" + p.DiscoveryWarning
	}

	return message
}

func (d *goTargetDecision) shouldInstall() bool {
	return d.Action == goTargetInstallUpdate || d.Action == goTargetInstallUnknown || d.Action == goTargetInstallPinned
}

func (d *goTargetDecision) PackageInfo() PackageInfo {
	return PackageInfo{
		Name:           d.ToolName,
		CurrentVersion: d.CurrentVersion,
		NewVersion:     d.displayNewVersion(),
	}
}

func (d *goTargetDecision) displayNewVersion() string {
	if d.LatestVersion != "" {
		return d.LatestVersion
	}

	if strings.HasSuffix(d.InstallTarget, latestVersionSuffix) {
		return latestVersionSuffix
	}

	return d.InstallTarget
}

func planPackages(decisions []*goTargetDecision) []PackageInfo {
	packages := make([]PackageInfo, 0, len(decisions))
	for i := range decisions {
		decision := decisions[i]
		packages = append(packages, decision.PackageInfo())
	}

	return packages
}

// extractToolName はパッケージパスからツール名を抽出します
// 例: "github.com/golangci/golangci-lint/cmd/golangci-lint@latest" -> "golangci-lint"
// 例: "github.com/evilmartians/lefthook/v2@latest" -> "lefthook"
func extractToolName(pkg string) string {
	// @version を除去
	if idx := strings.Index(pkg, "@"); idx != -1 {
		pkg = pkg[:idx]
	}

	// 最後のパスセグメントを取得（SIV の /vN が末尾の場合は 1 つ手前をツール名とする）
	parts := strings.Split(pkg, "/")

	last := parts[len(parts)-1]
	if len(parts) >= 2 {
		if _, ok := parseMajorVersionSegment(last); ok {
			return parts[len(parts)-2]
		}
	}

	return last
}

// DefaultGoTargets はよく使われるGoツールのデフォルトリストを返します。
// 設定ファイルで targets が未指定の場合の参考として使用できます。
func DefaultGoTargets() []string {
	return []string{
		"golang.org/x/tools/gopls@latest",
		"github.com/golangci/golangci-lint/cmd/golangci-lint@latest",
		"github.com/go-delve/delve/cmd/dlv@latest",
		"github.com/fatih/gomodifytags@latest",
		"github.com/cweill/gotests/gotests@latest",
		"github.com/josharian/impl@latest",
	}
}

// ListInstalledGoTools は $GOPATH/bin または $GOBIN にインストールされたツールを一覧表示します。
func ListInstalledGoTools() ([]string, error) {
	// GOBIN を優先、なければ GOPATH/bin
	gobin := os.Getenv("GOBIN")
	if gobin == "" {
		gopath := os.Getenv("GOPATH")
		if gopath == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, err
			}

			gopath = home + "/go"
		}

		gobin = gopath + "/bin"
	}

	entries, err := os.ReadDir(gobin)
	if err != nil {
		return nil, fmt.Errorf("$GOBIN (%s) の読み取りに失敗: %w", gobin, err)
	}

	var tools []string

	for _, entry := range entries {
		if !entry.IsDir() {
			tools = append(tools, entry.Name())
		}
	}

	return tools, nil
}

// GoBinaryInfo は "go version -m <binary>" の出力から取得したバイナリ情報を保持します。
type GoBinaryInfo struct {
	BinaryPath       string // バイナリの絶対パス
	BinaryName       string // filepath.Base(BinaryPath)、.exe を含む（trim しない）
	PackagePath      string // `path` 行 → go install に使う
	ModulePath       string // `mod` 行フィールド2（モジュールルート）
	InstalledVersion string // `mod` 行フィールド3
	GoVersion        string // ParseGoBinaryInfo では設定しない（将来タスクで対応予定）
}

// UpdateTarget は go install に渡すパスを返す（PackagePath + "@latest"）。
// フィールドではなくメソッドにすることで PackagePath との不整合を防ぐ。
// レシーバが nil の場合は空文字を返す。
func (i *GoBinaryInfo) UpdateTarget() string {
	if i == nil || i.PackagePath == "" {
		return ""
	}

	return i.PackagePath + "@latest"
}

// DiscoverResult は DiscoverGoBinaries / DiscoverGoBinariesInDir の結果を保持します。
type DiscoverResult struct {
	Detected []GoBinaryInfo
	Skipped  []SkippedBinary
}

// SkippedBinary はスキャン中にスキップされたバイナリの情報を保持します。
type SkippedBinary struct {
	Name   string
	Reason string // "Go モジュール情報なし" / "バックアップファイル"
}

// runGoVersionM は "go version -m <binaryPath>" を実行して出力を返します。
func runGoVersionM(ctx context.Context, binaryPath string) ([]byte, error) {
	return runCommandOutputWithLocaleC(ctx, "go", []string{"version", "-m", binaryPath}, "go version -m の実行に失敗: %w")
}

// discoverInDir は binDir 内のバイナリをスキャンし、DiscoverResult を返します。
// runCmd はテスト時に fakeRunCmd を注入できる関数パラメータです。
func discoverInDir(ctx context.Context, binDir string,
	runCmd func(context.Context, string) ([]byte, error)) (*DiscoverResult, error) {
	entries, err := os.ReadDir(binDir)
	if err != nil {
		return nil, fmt.Errorf("%s の読み取りに失敗: %w", binDir, err)
	}

	result := &DiscoverResult{}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		// *~ / *.exe~ パターン（バックアップファイル）を除外
		if strings.HasSuffix(name, "~") {
			result.Skipped = append(result.Skipped, SkippedBinary{
				Name:   name,
				Reason: "バックアップファイル",
			})

			continue
		}

		fullPath := filepath.Join(binDir, name)

		output, err := runCmd(ctx, fullPath)
		if err != nil {
			// コンテキストキャンセル・期限切れの場合はスキャンを中断する
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil, err
			}

			result.Skipped = append(result.Skipped, SkippedBinary{
				Name:   name,
				Reason: "Go モジュール情報なし",
			})

			continue
		}

		info, err := ParseGoBinaryInfo(fullPath, string(output))
		if err != nil {
			result.Skipped = append(result.Skipped, SkippedBinary{
				Name:   name,
				Reason: "Go モジュール情報なし",
			})

			continue
		}

		result.Detected = append(result.Detected, *info)
	}

	return result, nil
}

// DiscoverGoBinariesInDir は指定ディレクトリ内の Go バイナリ情報を収集します。
func DiscoverGoBinariesInDir(ctx context.Context, binDir string) (*DiscoverResult, error) {
	return discoverInDir(ctx, binDir, runGoVersionM)
}

// DiscoverGoBinaries は $GOBIN → $GOPATH/bin → ~/go/bin の順でパスを解決し、
// Go バイナリ情報を収集します。
func DiscoverGoBinaries(ctx context.Context) (*DiscoverResult, error) {
	binDir := os.Getenv("GOBIN")
	if binDir == "" {
		gopath := os.Getenv("GOPATH")
		if gopath == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, fmt.Errorf("ホームディレクトリの取得に失敗: %w", err)
			}

			gopath = filepath.Join(home, "go")
		}

		// GOPATH は OS によってはパスリスト（Unix では ":" 区切り、Windows では ";" 区切り）に
		// なり得るため、filepath.SplitList で先頭エントリを取得してから "bin" を連結する。
		// 先頭エントリが空の場合（区切り文字のみの GOPATH 等）は ~/go にフォールバックする。
		gopathEntries := filepath.SplitList(gopath)
		firstEntry := ""

		if len(gopathEntries) > 0 {
			firstEntry = gopathEntries[0]
		}

		if firstEntry == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, fmt.Errorf("ホームディレクトリの取得に失敗: %w", err)
			}

			firstEntry = filepath.Join(home, "go")
		}

		binDir = filepath.Join(firstEntry, "bin")
	}

	return DiscoverGoBinariesInDir(ctx, binDir)
}

// ParseGoBinaryInfo は "go version -m <binary>" の出力を解析し、GoBinaryInfo を返します。
// path 行が存在しない場合は nil と error を返します。
func ParseGoBinaryInfo(binaryPath, output string) (*GoBinaryInfo, error) {
	info := &GoBinaryInfo{
		BinaryPath: binaryPath,
		BinaryName: filepath.Base(binaryPath),
	}

	foundPath := false
	scanner := bufio.NewScanner(strings.NewReader(output))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		fields := strings.Fields(line)

		if len(fields) >= 2 && fields[0] == "path" {
			info.PackagePath = fields[1]
			foundPath = true
		}

		if len(fields) >= 3 && fields[0] == "mod" {
			info.ModulePath = fields[1]
			info.InstalledVersion = fields[2]
		}
	}

	if !foundPath {
		return nil, fmt.Errorf("go version -m の出力に path 行が見つかりませんでした: %s", binaryPath)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("go version -m 出力のスキャン中にエラーが発生しました: %w", err)
	}

	return info, nil
}
