package updater

import (
	"fmt"
	"strconv"
	"strings"
)

// maxMajorVersionProbeSteps は現在のメジャーバージョンから探索する最大ステップ数です。
// 無限ループや過剰なネットワーク問い合わせを防ぎます。
const maxMajorVersionProbeSteps = 10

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

// NormalizeGoPackagePath は Go パッケージパスから SIV のメジャーバージョンセグメント（/v2, /v3 等）を
// 除いた正規化パスを返します。同一ツールのメジャーバージョン違いを照合・重複判定するために使います。
func NormalizeGoPackagePath(packagePath string) string {
	trimmed := strings.TrimSpace(packagePath)
	if trimmed == "" {
		return ""
	}

	parts := strings.Split(trimmed, "/")
	out := make([]string, 0, len(parts))
	removed := false

	for i, part := range parts {
		// 先頭セグメント（ホスト名など）は除外し、最初に見つかった /vN セグメントのみ取り除く
		if i > 0 && !removed {
			if _, ok := parseMajorVersionSegment(part); ok {
				removed = true
				continue
			}
		}

		out = append(out, part)
	}

	return strings.Join(out, "/")
}

// buildPackagePathForMajor は現在の modulePath / packagePath の親子関係をもとに、
// 指定した targetMajor に対応するパッケージパスを組み立てます。
func buildPackagePathForMajor(modulePath, packagePath string, targetMajor int) (string, bool) {
	modulePath = strings.TrimSpace(modulePath)

	packagePath = strings.TrimSpace(packagePath)
	if modulePath == "" || packagePath == "" {
		return "", false
	}

	baseModule, _ := splitModuleMajor(modulePath)
	nextModule := buildModulePathForMajor(baseModule, targetMajor)

	if packagePath == modulePath {
		return nextModule, true
	}

	if strings.HasPrefix(packagePath, modulePath+"/") {
		subPath := strings.TrimPrefix(packagePath, modulePath)
		return nextModule + subPath, true
	}

	return "", false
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
