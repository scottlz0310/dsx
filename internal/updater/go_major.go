package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// maxMajorVersionProbeSteps は現在のメジャーバージョンから探索する最大ステップ数です。
// 無限ループや過剰なネットワーク問い合わせを防ぎます。
const maxMajorVersionProbeSteps = 10

type goModDownloadJSON struct {
	Dir   string `json:"Dir"`
	Error string `json:"Error"`
}

// parseMajorVersionSegment は Go Modules の Semantic Import Versioning（SIV）に従い、
// パスセグメントが v2 以降の有効なメジャーバージョン表記（例: "v2", "v3", "v10"）かを判定します。
// v0, v1, 先頭ゼロ（v02 等）, 非数値を含む表記は無効として false を返します。
func parseMajorVersionSegment(seg string) (int, bool) {
	if len(seg) < 2 || seg[0] != 'v' {
		return 0, false
	}

	numStr := seg[1:]
	if numStr[0] == '0' {
		return 0, false
	}

	for i := 0; i < len(numStr); i++ {
		if numStr[i] < '0' || numStr[i] > '9' {
			return 0, false
		}
	}

	major, err := strconv.Atoi(numStr)
	if err != nil || major < 2 {
		return 0, false
	}

	return major, true
}

// splitModuleMajor はモジュールパスからベースモジュールパスとメジャーバージョン番号を分離します。
// 末尾に /vN（N >= 2）がある場合は (prefix, N) を返し、それ以外は (modulePath, 1) を返します。
func splitModuleMajor(modulePath string) (baseModule string, major int) {
	trimmed := strings.TrimSpace(modulePath)

	idx := strings.LastIndex(trimmed, "/")
	if idx <= 0 {
		return trimmed, 1
	}

	if v, ok := parseMajorVersionSegment(trimmed[idx+1:]); ok {
		return trimmed[:idx], v
	}

	return trimmed, 1
}

// buildModulePathForMajor はベースモジュールパスとメジャーバージョン番号からモジュールパスを組み立てます。
func buildModulePathForMajor(baseModule string, major int) string {
	if major <= 1 {
		return baseModule
	}

	return fmt.Sprintf("%s/v%d", baseModule, major)
}

// extractPackageSubPath は modulePath に対する packagePath の相対サブパス（先頭 "/" 付き、ルートなら ""）を返します。
// packagePath が modulePath 配下にない場合は false を返します。
func extractPackageSubPath(modulePath, packagePath string) (string, bool) {
	modulePath = strings.TrimSpace(modulePath)

	packagePath = strings.TrimSpace(packagePath)
	if modulePath == "" || packagePath == "" {
		return "", false
	}

	if packagePath == modulePath {
		return "", true
	}

	if strings.HasPrefix(packagePath, modulePath+"/") {
		return strings.TrimPrefix(packagePath, modulePath), true
	}

	return "", false
}

// MatchGoModulePackage は baseModule と相対サブパス（"" または "/cmd/foo"）に対し、
// targetPkgPath が同一ツールの SIV パス（v0/v1 または /v2 以降）に一致するかを厳密に判定します。
// 通常のサブディレクトリにある "/v2" 等は誤一致しません。
func MatchGoModulePackage(baseModule, subPath, targetPkgPath string) (targetMajor int, ok bool) {
	baseModule = strings.TrimSpace(baseModule)
	targetPkgPath = strings.TrimSpace(targetPkgPath)

	if baseModule == "" || targetPkgPath == "" {
		return 0, false
	}

	if targetPkgPath == baseModule+subPath {
		return 1, true
	}

	prefix := baseModule + "/"
	if !strings.HasPrefix(targetPkgPath, prefix) {
		return 0, false
	}

	rest := strings.TrimPrefix(targetPkgPath, prefix)
	if subPath == "" {
		return parseMajorVersionSegment(rest)
	}

	if !strings.HasSuffix(rest, subPath) {
		return 0, false
	}

	versionSeg := strings.TrimSuffix(rest, subPath)

	return parseMajorVersionSegment(versionSeg)
}

// MatchGoBinaryMajorTarget は検出済みバイナリの ModulePath と PackagePath を使って、
// targetPkgPath が同一ツールの SIV パス（同一メジャーまたは別メジャー）かを厳密に判定します。
func MatchGoBinaryMajorTarget(info *GoBinaryInfo, targetPkgPath string) (detectedMajor, targetMajor int, ok bool) {
	if info == nil {
		return 0, 0, false
	}

	subPath, ok := extractPackageSubPath(info.ModulePath, info.PackagePath)
	if !ok {
		return 0, 0, false
	}

	baseModule, detectedMajor := splitModuleMajor(info.ModulePath)

	targetMajor, ok = MatchGoModulePackage(baseModule, subPath, targetPkgPath)
	if !ok {
		return 0, 0, false
	}

	return detectedMajor, targetMajor, true
}

// buildPackagePathForMajor は現在の modulePath / packagePath の親子関係をもとに、
// 指定した targetMajor に対応するパッケージパスを組み立てます。
func buildPackagePathForMajor(modulePath, packagePath string, targetMajor int) (string, bool) {
	subPath, ok := extractPackageSubPath(modulePath, packagePath)
	if !ok {
		return "", false
	}

	baseModule, _ := splitModuleMajor(modulePath)
	nextModule := buildModulePathForMajor(baseModule, targetMajor)

	return nextModule + subPath, true
}

// isStableVersionForMajor は取得したバージョン文字列が指定メジャー番号の安定版かを判定します。
// プレリリース（-rc.1 や疑似バージョン）や +incompatible 付きバージョンは除外します。
func isStableVersionForMajor(version string, major int) bool {
	trimmed := strings.TrimSpace(version)
	if trimmed == "" {
		return false
	}

	if strings.Contains(trimmed, "-") || strings.Contains(trimmed, "+") {
		return false
	}

	prefix := fmt.Sprintf("v%d.", major)

	return strings.HasPrefix(trimmed, prefix)
}

// extractMajorFromVersion は "v3.0.0" のようなバージョン文字列からメジャー番号を抽出します。
func extractMajorFromVersion(version string) (int, bool) {
	trimmed := strings.TrimSpace(version)
	if !strings.HasPrefix(trimmed, "v") {
		return 0, false
	}

	rest := trimmed[1:]

	dotIdx := strings.IndexByte(rest, '.')
	if dotIdx <= 0 {
		return 0, false
	}

	major, err := strconv.Atoi(rest[:dotIdx])
	if err != nil || major < 0 {
		return 0, false
	}

	return major, true
}

// defaultVerifyMajorPackage は指定されたモジュール・バージョンをダウンロードし、
// 移行先パッケージパスにインストール可能な main パッケージが存在することを検証します。
func defaultVerifyMajorPackage(ctx context.Context, modulePath, packagePath, version string) (bool, error) {
	subPath, ok := extractPackageSubPath(modulePath, packagePath)
	if !ok {
		return false, nil
	}

	output, err := runCommandOutputWithLocaleC(
		ctx,
		"go",
		[]string{"mod", "download", "-json", modulePath + "@" + version},
		"go mod download -json の実行に失敗: %w",
	)
	if err != nil {
		return false, err
	}

	var payload goModDownloadJSON
	if err := json.Unmarshal(output, &payload); err != nil {
		return false, fmt.Errorf(
			"go mod download -json の解析に失敗: %w",
			buildCommandOutputErr(err, output),
		)
	}

	if strings.TrimSpace(payload.Error) != "" || strings.TrimSpace(payload.Dir) == "" {
		return false, nil
	}

	return verifyGoMainPackageInDir(ctx, payload.Dir, subPath)
}

// verifyGoMainPackageInDir は展開済みモジュールディレクトリ内で実際の go list を実行し、
// 現在の Go 環境・ビルド条件（GOFLAGS / GOOS / GOARCH 等）でビルド可能な package main が存在するかを判定します。
func verifyGoMainPackageInDir(ctx context.Context, moduleDir, subPath string) (bool, error) {
	relPkg := "."
	if subPath != "" {
		relPkg = "." + subPath
	}

	env := append(localeCEnv(), "GOWORK=off")

	cmd := exec.CommandContext(ctx, "go", "list", "-f", "{{.Name}}", relPkg)
	cmd.Dir = moduleDir
	cmd.Env = env

	output, err := cmd.CombinedOutput()
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return false, ctxErr
		}

		return false, nil
	}

	return strings.TrimSpace(string(output)) == "main", nil
}
