package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ValidateOptions は Validate の追加オプションです。
type ValidateOptions struct {
	// KnownSysManagers を指定すると、sys.enable の未知マネージャを警告します。
	// nil/空の場合はチェックしません。
	KnownSysManagers map[string]struct{}
}

// ValidationIssue は設定検証で見つかった問題（エラー/警告）です。
type ValidationIssue struct {
	Field   string
	Message string
}

func (i ValidationIssue) String() string {
	field := strings.TrimSpace(i.Field)
	if field == "" {
		return strings.TrimSpace(i.Message)
	}

	return fmt.Sprintf("%s: %s", field, strings.TrimSpace(i.Message))
}

// ValidationResult は設定検証結果です。
type ValidationResult struct {
	Errors   []ValidationIssue
	Warnings []ValidationIssue
}

// Validate は設定内容を検証し、問題点（エラー/警告）を返します。
func Validate(cfg *Config, opts ValidateOptions) ValidationResult {
	var result ValidationResult

	if cfg == nil {
		result.Errors = append(result.Errors, ValidationIssue{Field: "config", Message: "設定が nil です"})
		return result
	}

	if cfg.Version != 1 {
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   "version",
			Message: fmt.Sprintf("未対応のバージョンです: %d（対応: 1）", cfg.Version),
		})
	}

	validateControl(&result, cfg)
	validateRepo(&result, cfg)
	validateSecrets(&result, cfg)
	validateDiagnostics(&result, cfg)
	validateSys(&result, cfg, opts)

	return result
}

func validateDiagnostics(result *ValidationResult, cfg *Config) {
	diag := cfg.Diagnostics
	if !diag.Enabled {
		return
	}

	switch diag.Capture {
	case DiagnosticsCaptureAnomaly, DiagnosticsCaptureAll:
	default:
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   "diagnostics.capture",
			Message: fmt.Sprintf("未対応の指定です: %q（対応: %s, %s）", diag.Capture, DiagnosticsCaptureAnomaly, DiagnosticsCaptureAll),
		})
	}

	if diag.MaxFiles < 1 {
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   "diagnostics.max_files",
			Message: "1以上を指定してください",
		})
	}

	if diag.MaxTotalMB < 1 {
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   "diagnostics.max_total_mb",
			Message: "1以上を指定してください",
		})
	}

	if dir := strings.TrimSpace(diag.Dir); dir != "" && !filepath.IsAbs(dir) {
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   "diagnostics.dir",
			Message: fmt.Sprintf("絶対パスを指定してください: %q（空なら OS ごとの既定の保存先）", diag.Dir),
		})
	}
}

func validateControl(result *ValidationResult, cfg *Config) {
	if cfg.Control.Concurrency <= 0 {
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   "control.concurrency",
			Message: "1以上を指定してください",
		})
	}

	timeout := strings.TrimSpace(cfg.Control.Timeout)
	if timeout == "" {
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   fieldControlTimeout,
			Message: "空です（例: \"10m\"）",
		})

		return
	}

	parsed, err := time.ParseDuration(timeout)
	if err != nil {
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   fieldControlTimeout,
			Message: fmt.Sprintf("不正な期間です: %q（例: \"10m\"）", timeout),
		})

		return
	}

	if parsed <= 0 {
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   fieldControlTimeout,
			Message: fmt.Sprintf("0より大きい値を指定してください: %q", timeout),
		})
	}
}

func validateRepo(result *ValidationResult, cfg *Config) {
	root := strings.TrimSpace(cfg.Repo.Root)
	if root == "" {
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   fieldRepoRoot,
			Message: "空です（例: \"~/src\" ではなくフルパスで指定してください）",
		})

		return
	}

	if strings.HasPrefix(root, "~") {
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   fieldRepoRoot,
			Message: fmt.Sprintf("チルダ（~）は自動展開されません: %q（フルパスで指定してください）", root),
		})

		return
	}

	cleaned := filepath.Clean(root)

	info, err := os.Stat(cleaned)
	switch {
	case err == nil:
		if !info.IsDir() {
			result.Errors = append(result.Errors, ValidationIssue{
				Field:   fieldRepoRoot,
				Message: fmt.Sprintf("ディレクトリではありません: %s", cleaned),
			})
		}
	case os.IsNotExist(err):
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   fieldRepoRoot,
			Message: fmt.Sprintf("ディレクトリが存在しません: %s（必要なら作成するか、`dsx config init` を再実行してください）", cleaned),
		})
	default:
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   fieldRepoRoot,
			Message: fmt.Sprintf("ディレクトリの確認に失敗しました: %s: %v", cleaned, err),
		})
	}

	protocol := strings.ToLower(strings.TrimSpace(cfg.Repo.GitHub.Protocol))
	switch protocol {
	case "https", "ssh":
		// ok
	case "":
		result.Warnings = append(result.Warnings, ValidationIssue{
			Field:   "repo.github.protocol",
			Message: "空です（既定値: https）",
		})
	default:
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   "repo.github.protocol",
			Message: fmt.Sprintf("不正な値です: %q（https または ssh を指定してください）", cfg.Repo.GitHub.Protocol),
		})
	}

	allowedTargets := map[string]struct{}{
		RepoCleanupTargetMerged:   {},
		RepoCleanupTargetSquashed: {},
	}

	for _, target := range cfg.Repo.Cleanup.Target {
		trimmed := strings.ToLower(strings.TrimSpace(target))
		if trimmed == "" {
			continue
		}

		if _, ok := allowedTargets[trimmed]; ok {
			continue
		}

		result.Warnings = append(result.Warnings, ValidationIssue{
			Field:   "repo.cleanup.target",
			Message: fmt.Sprintf("未知の対象が含まれています（cleanup実装時に影響する可能性があります）: %q", target),
		})
	}
}

func validateSecrets(result *ValidationResult, cfg *Config) {
	if !cfg.Secrets.Enabled {
		return
	}

	provider := strings.ToLower(strings.TrimSpace(cfg.Secrets.Provider))
	if provider == "" {
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   fieldSecretsProvider,
			Message: "空です（例: bitwarden）",
		})

		return
	}

	if provider != secretsProviderBitwarden {
		result.Errors = append(result.Errors, ValidationIssue{
			Field:   fieldSecretsProvider,
			Message: fmt.Sprintf("未対応のプロバイダです: %q（対応: bitwarden）", cfg.Secrets.Provider),
		})
	}
}

func validateSys(result *ValidationResult, cfg *Config, opts ValidateOptions) {
	validateSysEnable(result, cfg, opts)
	validateSysManagers(result, cfg)
}

func validateSysEnable(result *ValidationResult, cfg *Config, opts ValidateOptions) {
	if len(opts.KnownSysManagers) == 0 || len(cfg.Sys.Enable) == 0 {
		return
	}

	unknownSet := make(map[string]struct{}, 2)
	duplicateSet := make(map[string]struct{}, 1)
	seen := make(map[string]struct{}, len(cfg.Sys.Enable))

	for _, name := range cfg.Sys.Enable {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			result.Warnings = append(result.Warnings, ValidationIssue{
				Field:   fieldSysEnable,
				Message: "空のマネージャ名が含まれています",
			})

			continue
		}

		if _, ok := seen[trimmed]; ok {
			duplicateSet[trimmed] = struct{}{}
		} else {
			seen[trimmed] = struct{}{}
		}

		if _, ok := opts.KnownSysManagers[trimmed]; !ok {
			unknownSet[trimmed] = struct{}{}
		}
	}

	duplicates := keysOfStringSet(duplicateSet)
	sort.Strings(duplicates)

	unknown := keysOfStringSet(unknownSet)
	sort.Strings(unknown)

	if len(duplicates) > 0 {
		result.Warnings = append(result.Warnings, ValidationIssue{
			Field:   fieldSysEnable,
			Message: fmt.Sprintf("重複指定されています: %v", duplicates),
		})
	}

	if len(unknown) > 0 {
		result.Warnings = append(result.Warnings, ValidationIssue{
			Field:   fieldSysEnable,
			Message: fmt.Sprintf("未知のマネージャが指定されています（typoの可能性があります）: %v", unknown),
		})
	}
}

func validateSysManagers(result *ValidationResult, cfg *Config) {
	if len(cfg.Sys.Managers) == 0 {
		return
	}

	if cargoCfg, ok := cfg.Sys.Managers[SysManagerCargo]; ok {
		validateCargoManagerConfig(result, cargoCfg)
	}

	if goCfg, ok := cfg.Sys.Managers[SysManagerGo]; ok {
		validateGoManagerConfig(result, goCfg)
	}
}

func validateGoManagerConfig(result *ValidationResult, goCfg ManagerConfig) {
	if len(goCfg) == 0 {
		return
	}

	keys := make([]string, 0, len(goCfg))
	for k := range goCfg {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	for _, key := range keys {
		field := fmt.Sprintf("sys.managers.%s.%s", SysManagerGo, key)
		val := goCfg[key]

		switch key {
		case GoConfigKeyTargets:
			switch v := val.(type) {
			case []string:
				// ok
			case []interface{}:
				for _, item := range v {
					if _, ok := item.(string); !ok {
						result.Errors = append(result.Errors, ValidationIssue{
							Field:   field,
							Message: fmt.Sprintf("文字列のリストで指定してください（不正な要素型: %T）", item),
						})

						break
					}
				}
			default:
				result.Errors = append(result.Errors, ValidationIssue{
					Field:   field,
					Message: fmt.Sprintf("文字列のリストで指定してください（指定値: %T）", val),
				})
			}
		case GoConfigKeyAllowMajor:
			if _, ok := val.(bool); !ok {
				result.Errors = append(result.Errors, ValidationIssue{
					Field:   field,
					Message: fmt.Sprintf("真偽値（true/false）で指定してください（指定値: %T）", val),
				})
			}
		default:
			result.Warnings = append(result.Warnings, ValidationIssue{
				Field:   field,
				Message: "未知の設定項目が指定されています（typoの可能性があります）",
			})
		}
	}
}

func validateCargoManagerConfig(result *ValidationResult, cargoCfg ManagerConfig) {
	if len(cargoCfg) == 0 {
		return
	}

	keys := make([]string, 0, len(cargoCfg))
	for k := range cargoCfg {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	for _, key := range keys {
		field := fmt.Sprintf("sys.managers.%s.%s", SysManagerCargo, key)
		val := cargoCfg[key]

		switch key {
		case CargoConfigKeyGit, CargoConfigKeyLocked:
			if _, ok := val.(bool); !ok {
				result.Errors = append(result.Errors, ValidationIssue{
					Field:   field,
					Message: fmt.Sprintf("真偽値（true/false）で指定してください（指定値: %T）", val),
				})
			}
		default:
			result.Warnings = append(result.Warnings, ValidationIssue{
				Field:   field,
				Message: "未知の設定項目が指定されています（typoの可能性があります）",
			})
		}
	}
}

func keysOfStringSet(set map[string]struct{}) []string {
	if len(set) == 0 {
		return nil
	}

	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}

	return keys
}
