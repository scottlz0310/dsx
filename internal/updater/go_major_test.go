package updater

import (
	"archive/zip"
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/scottlz0310/dsx/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseMajorVersionSegment(t *testing.T) {
	tests := []struct {
		name      string
		seg       string
		wantMajor int
		wantOK    bool
	}{
		{name: "v2 は有効", seg: "v2", wantMajor: 2, wantOK: true},
		{name: "v3 は有効", seg: "v3", wantMajor: 3, wantOK: true},
		{name: "v10 は有効", seg: "v10", wantMajor: 10, wantOK: true},
		{name: "空文字は無効", seg: "", wantMajor: 0, wantOK: false},
		{name: "v のみは無効", seg: "v", wantMajor: 0, wantOK: false},
		{name: "v0 は無効", seg: "v0", wantMajor: 0, wantOK: false},
		{name: "v1 は無効", seg: "v1", wantMajor: 0, wantOK: false},
		{name: "先頭ゼロ v02 は無効", seg: "v02", wantMajor: 0, wantOK: false},
		{name: "非数字を含む v2a は無効", seg: "v2a", wantMajor: 0, wantOK: false},
		{name: "大文字 V2 は無効", seg: "V2", wantMajor: 0, wantOK: false},
		{name: "負数 v-2 は無効", seg: "v-2", wantMajor: 0, wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			major, ok := parseMajorVersionSegment(tt.seg)
			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.wantMajor, major)
		})
	}
}

func TestSplitAndBuildModuleMajor(t *testing.T) {
	tests := []struct {
		name       string
		modulePath string
		wantBase   string
		wantMajor  int
	}{
		{
			name:       "v2 モジュール",
			modulePath: "github.com/scottlz0310/mcp-docker/v2",
			wantBase:   "github.com/scottlz0310/mcp-docker",
			wantMajor:  2,
		},
		{
			name:       "v3 モジュール",
			modulePath: "github.com/go-task/task/v3",
			wantBase:   "github.com/go-task/task",
			wantMajor:  3,
		},
		{
			name:       "サフィックスなし（v0/v1）",
			modulePath: "github.com/evilmartians/lefthook",
			wantBase:   "github.com/evilmartians/lefthook",
			wantMajor:  1,
		},
		{
			name:       "gopkg.in 形式はそのまま",
			modulePath: "gopkg.in/yaml.v3",
			wantBase:   "gopkg.in/yaml.v3",
			wantMajor:  1,
		},
		{
			name:       "スラッシュなし",
			modulePath: "v2",
			wantBase:   "v2",
			wantMajor:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base, major := splitModuleMajor(tt.modulePath)
			assert.Equal(t, tt.wantBase, base)
			assert.Equal(t, tt.wantMajor, major)
			assert.Equal(t, tt.modulePath, buildModulePathForMajor(base, major))
		})
	}
}

func TestMatchGoBinaryMajorTarget(t *testing.T) {
	tests := []struct {
		name              string
		info              *GoBinaryInfo
		targetPkgPath     string
		wantDetectedMajor int
		wantTargetMajor   int
		wantOK            bool
	}{
		{
			name: "サブパッケージ付き v3 バイナリと v2 ターゲットは SIV 一致",
			info: &GoBinaryInfo{
				ModulePath:  "github.com/scottlz0310/mcp-docker/v3",
				PackagePath: "github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker",
			},
			targetPkgPath:     "github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker",
			wantDetectedMajor: 3,
			wantTargetMajor:   2,
			wantOK:            true,
		},
		{
			name: "ルートパッケージ v2 バイナリと v1 ターゲットは SIV 一致",
			info: &GoBinaryInfo{
				ModulePath:  "github.com/evilmartians/lefthook/v2",
				PackagePath: "github.com/evilmartians/lefthook/v2",
			},
			targetPkgPath:     "github.com/evilmartians/lefthook",
			wantDetectedMajor: 2,
			wantTargetMajor:   1,
			wantOK:            true,
		},
		{
			name: "通常サブディレクトリ /cmd/v2/cli と /cmd/cli は別コマンドのため不一致",
			info: &GoBinaryInfo{
				ModulePath:  "example.com/acme/tool",
				PackagePath: "example.com/acme/tool/cmd/v2/cli",
			},
			targetPkgPath: "example.com/acme/tool/cmd/cli",
			wantOK:        false,
		},
		{
			name: "通常サブディレクトリ /cmd/v2/cli を持つモジュールの SIV v2 とは一致",
			info: &GoBinaryInfo{
				ModulePath:  "example.com/acme/tool",
				PackagePath: "example.com/acme/tool/cmd/v2/cli",
			},
			targetPkgPath:     "example.com/acme/tool/v2/cmd/v2/cli",
			wantDetectedMajor: 1,
			wantTargetMajor:   2,
			wantOK:            true,
		},
		{
			name:          "info が nil なら不一致",
			info:          nil,
			targetPkgPath: "github.com/foo/bar",
			wantOK:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dMaj, tMaj, ok := MatchGoBinaryMajorTarget(tt.info, tt.targetPkgPath)
			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.wantDetectedMajor, dMaj)
			assert.Equal(t, tt.wantTargetMajor, tMaj)
		})
	}
}

func TestBuildPackagePathForMajor(t *testing.T) {
	tests := []struct {
		name        string
		modulePath  string
		packagePath string
		targetMajor int
		want        string
		wantOK      bool
	}{
		{
			name:        "サブパッケージ付き v2 -> v3",
			modulePath:  "github.com/scottlz0310/mcp-docker/v2",
			packagePath: "github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker",
			targetMajor: 3,
			want:        "github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker",
			wantOK:      true,
		},
		{
			name:        "サブパッケージ付き v1 -> v2",
			modulePath:  "github.com/golangci/golangci-lint",
			packagePath: "github.com/golangci/golangci-lint/cmd/golangci-lint",
			targetMajor: 2,
			want:        "github.com/golangci/golangci-lint/v2/cmd/golangci-lint",
			wantOK:      true,
		},
		{
			name:        "ルートパッケージ v1 -> v2",
			modulePath:  "github.com/evilmartians/lefthook",
			packagePath: "github.com/evilmartians/lefthook",
			targetMajor: 2,
			want:        "github.com/evilmartians/lefthook/v2",
			wantOK:      true,
		},
		{
			name:        "modulePath と packagePath が無関係なら失敗",
			modulePath:  "github.com/foo/bar",
			packagePath: "github.com/other/baz",
			targetMajor: 2,
			want:        "",
			wantOK:      false,
		},
		{
			name:        "空文字は失敗",
			modulePath:  "",
			packagePath: "github.com/foo/bar",
			targetMajor: 2,
			want:        "",
			wantOK:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := buildPackagePathForMajor(tt.modulePath, tt.packagePath, tt.targetMajor)
			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestIsStableVersionForMajor(t *testing.T) {
	tests := []struct {
		name    string
		version string
		major   int
		want    bool
	}{
		{name: "安定版 v3.0.0", version: "v3.0.0", major: 3, want: true},
		{name: "安定版 v2.15.0", version: "v2.15.0", major: 2, want: true},
		{name: "プレリリースは除外", version: "v3.0.0-rc.1", major: 3, want: false},
		{name: "疑似バージョンは除外", version: "v3.0.0-20261201000000-abcdef123456", major: 3, want: false},
		{name: "incompatible は除外", version: "v2.0.0+incompatible", major: 2, want: false},
		{name: "メジャー番号不一致は除外", version: "v2.9.0", major: 3, want: false},
		{name: "空文字は除外", version: "", major: 2, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isStableVersionForMajor(tt.version, tt.major))
		})
	}
}

// writeLocalProxyModule は GOPROXY=file:///... 用の最小モジュールファイル群を生成します。
func writeLocalProxyModule(t *testing.T, proxyRoot, modulePath, version, goMod string, files map[string]string) {
	t.Helper()

	vDir := filepath.Join(proxyRoot, filepath.FromSlash(modulePath), "@v")
	require.NoError(t, os.MkdirAll(vDir, 0o755))

	listPath := filepath.Join(vDir, "list")

	existing, readErr := os.ReadFile(listPath)
	if readErr != nil && !os.IsNotExist(readErr) {
		require.NoError(t, readErr)
	}

	require.NoError(t, os.WriteFile(listPath, append(existing, []byte(version+"\n")...), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(vDir, version+".info"), []byte(`{"Version":"`+version+`","Time":"2026-12-01T00:00:00Z"}`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(vDir, version+".mod"), []byte(goMod), 0o600))

	zipPath := filepath.Join(vDir, version+".zip")
	zf, err := os.Create(zipPath)
	require.NoError(t, err)

	zw := zip.NewWriter(zf)
	prefix := modulePath + "@" + version + "/"

	modWriter, err := zw.Create(prefix + "go.mod")
	require.NoError(t, err)
	_, err = modWriter.Write([]byte(goMod))
	require.NoError(t, err)

	for relPath, content := range files {
		fw, createErr := zw.Create(prefix + relPath)
		require.NoError(t, createErr)

		_, writeErr := fw.Write([]byte(content))
		require.NoError(t, writeErr)
	}

	require.NoError(t, zw.Close())
	require.NoError(t, zf.Close())
}

func fileProxyURL(dir string) string {
	slash := filepath.ToSlash(dir)
	if slash != "" && slash[0] != '/' {
		slash = "/" + slash
	}

	return (&url.URL{Scheme: "file", Path: slash}).String()
}

func TestDefaultVerifyMajorPackage_LocalProxy(t *testing.T) {
	proxyRoot := t.TempDir()
	modCache := t.TempDir()
	t.Setenv("GOPROXY", fileProxyURL(proxyRoot))
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GOMODCACHE", modCache)
	t.Setenv("GOFLAGS", "-modcacherw")

	// 1. 通常の main パッケージ（有効）
	writeLocalProxyModule(t, proxyRoot, "example.com/acme/oktool/v3", "v3.0.0",
		"module example.com/acme/oktool/v3\n\ngo 1.24\n",
		map[string]string{
			"cmd/oktool/main.go": "package main\nfunc main() {}\n",
			"pkg/lib/lib.go":     "package lib\n",
		},
	)

	// 2. replace ディレクティブ付き go.mod（go install pkg@version が拒否するため無効）
	writeLocalProxyModule(t, proxyRoot, "example.com/acme/replacetool/v2", "v2.1.0",
		"module example.com/acme/replacetool/v2\n\ngo 1.24\n",
		map[string]string{
			"cmd/replacetool/main.go": "package main\nfunc main() {}\n",
		},
	)
	writeLocalProxyModule(t, proxyRoot, "example.com/acme/replacetool/v3", "v3.0.0",
		"module example.com/acme/replacetool/v3\n\ngo 1.24\n\nreplace example.com/foo => ./local\n",
		map[string]string{
			"cmd/replacetool/main.go": "package main\nfunc main() {}\n",
		},
	)

	// 3. GOFLAGS のビルドタグで main / lib が切り替わるモジュール
	writeLocalProxyModule(t, proxyRoot, "example.com/acme/taggedtool/v3", "v3.0.0",
		"module example.com/acme/taggedtool/v3\n\ngo 1.24\n",
		map[string]string{
			"cmd/taggedtool/main.go": "//go:build !specialreview\n\npackage main\nfunc main() {}\n",
			"cmd/taggedtool/lib.go":  "//go:build specialreview\n\npackage lib\n",
		},
	)

	ctx := context.Background()

	ok, err := defaultVerifyMajorPackage(ctx, "example.com/acme/oktool/v3", "example.com/acme/oktool/v3/cmd/oktool", "v3.0.0")
	require.NoError(t, err)
	assert.True(t, ok, "通常の main パッケージは有効")

	ok, err = defaultVerifyMajorPackage(ctx, "example.com/acme/oktool/v3", "example.com/acme/oktool/v3/pkg/lib", "v3.0.0")
	require.NoError(t, err)
	assert.False(t, ok, "ライブラリパッケージは無効")

	ok, err = defaultVerifyMajorPackage(ctx, "example.com/acme/replacetool/v3", "example.com/acme/replacetool/v3/cmd/replacetool", "v3.0.0")
	require.NoError(t, err)
	assert.False(t, ok, "replace ディレクティブ付きモジュールは go install で拒否されるため無効")

	// replace 付き v3 は除外され、現行メジャー v2.1.0 の更新へ進むことを確認
	g := newTestGoUpdater(
		[]string{"example.com/acme/replacetool/v2/cmd/replacetool@latest"},
		[]GoBinaryInfo{{
			PackagePath:      "example.com/acme/replacetool/v2/cmd/replacetool",
			ModulePath:       "example.com/acme/replacetool/v2",
			InstalledVersion: "v2.0.0",
		}},
	)
	g.latestModuleVersion = func(_ context.Context, modulePath string) (string, error) {
		switch modulePath {
		case "example.com/acme/replacetool/v2":
			return "v2.1.0", nil
		case "example.com/acme/replacetool/v3":
			return "v3.0.0", nil
		default:
			return "", errors.New("not found")
		}
	}

	var installed []string

	g.installGoTarget = func(_ context.Context, target string) error {
		installed = append(installed, target)

		return nil
	}

	res, err := g.Update(ctx, UpdateOptions{})
	require.NoError(t, err)
	assert.Equal(t, 1, res.UpdatedCount)
	assert.Equal(t, []string{"example.com/acme/replacetool/v2/cmd/replacetool@latest"}, installed)
	assert.Equal(t, []PackageInfo{{Name: "replacetool", CurrentVersion: "v2.0.0", NewVersion: "v2.1.0"}}, res.Packages)

	// ビルドタグの反映確認
	ok, err = defaultVerifyMajorPackage(ctx, "example.com/acme/taggedtool/v3", "example.com/acme/taggedtool/v3/cmd/taggedtool", "v3.0.0")
	require.NoError(t, err)
	assert.True(t, ok, "タグなしでは main パッケージ")

	t.Setenv("GOFLAGS", "-modcacherw -tags=specialreview")

	ok, err = defaultVerifyMajorPackage(ctx, "example.com/acme/taggedtool/v3", "example.com/acme/taggedtool/v3/cmd/taggedtool", "v3.0.0")
	require.NoError(t, err)
	assert.False(t, ok, "GOFLAGS=-tags=specialreview のビルド条件を反映して無効")
}

func TestGoUpdater_ConfigDriftHintMessage(t *testing.T) {
	tests := []struct {
		name           string
		targets        []string
		detected       []GoBinaryInfo
		latestVersions map[string]string
		validMajor     map[string]bool
		installErr     error
		dryRun         bool
		wantHint       bool
	}{
		{
			name:    "メジャーアップ更新成功後に discover --apply 案内を表示する",
			targets: []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker",
				ModulePath:       "github.com/scottlz0310/mcp-docker/v2",
				InstalledVersion: "v2.46.0",
			}},
			latestVersions: map[string]string{
				"github.com/scottlz0310/mcp-docker/v2": "v2.46.0",
				"github.com/scottlz0310/mcp-docker/v3": "v3.0.0",
			},
			validMajor: map[string]bool{
				"github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@v3.0.0": true,
			},
			wantHint: true,
		},
		{
			name:    "メジャーアップ更新が失敗した場合は案内を表示しない",
			targets: []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker",
				ModulePath:       "github.com/scottlz0310/mcp-docker/v2",
				InstalledVersion: "v2.46.0",
			}},
			latestVersions: map[string]string{
				"github.com/scottlz0310/mcp-docker/v2": "v2.46.0",
				"github.com/scottlz0310/mcp-docker/v3": "v3.0.0",
			},
			validMajor: map[string]bool{
				"github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@v3.0.0": true,
			},
			installErr: errors.New("install failed"),
			wantHint:   false,
		},
		{
			name:    "既に新メジャー導入済みで config.yaml が旧メジャーのままならスキップ時も案内を表示する",
			targets: []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker",
				ModulePath:       "github.com/scottlz0310/mcp-docker/v3",
				InstalledVersion: "v3.0.0",
			}},
			latestVersions: map[string]string{
				"github.com/scottlz0310/mcp-docker/v3": "v3.0.0",
			},
			wantHint: true,
		},
		{
			name:    "DryRun でも既に手動導入済みで乖離があれば案内を表示する",
			targets: []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker",
				ModulePath:       "github.com/scottlz0310/mcp-docker/v3",
				InstalledVersion: "v3.0.0",
			}},
			latestVersions: map[string]string{
				"github.com/scottlz0310/mcp-docker/v3": "v3.0.0",
			},
			dryRun:   true,
			wantHint: true,
		},
		{
			name:    "同一メジャー内の通常更新では案内を表示しない",
			targets: []string{"github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker",
				ModulePath:       "github.com/scottlz0310/mcp-docker/v3",
				InstalledVersion: "v3.0.0",
			}},
			latestVersions: map[string]string{
				"github.com/scottlz0310/mcp-docker/v3": "v3.1.0",
			},
			wantHint: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := newTestGoUpdater(tt.targets, tt.detected)
			g.latestModuleVersion = func(_ context.Context, modulePath string) (string, error) {
				if v, ok := tt.latestVersions[modulePath]; ok {
					return v, nil
				}

				return "", errors.New("not found")
			}

			g.verifyMajorPackage = func(_ context.Context, _, packagePath, version string) (bool, error) {
				return tt.validMajor[packagePath+"@"+version], nil
			}

			g.installGoTarget = func(_ context.Context, _ string) error {
				return tt.installErr
			}

			res, err := g.Update(context.Background(), UpdateOptions{DryRun: tt.dryRun})
			require.NoError(t, err)

			if tt.wantHint {
				assert.Contains(t, res.Message, "dsx sys discover --apply")
			} else {
				assert.NotContains(t, res.Message, "dsx sys discover --apply")
			}
		})
	}
}

func TestGoUpdater_MajorVersionUpgrade(t *testing.T) {
	tests := []struct {
		name               string
		targets            []string
		cfg                config.ManagerConfig
		detected           []GoBinaryInfo
		latestVersions     map[string]string
		latestErrs         map[string]error
		validMajorPackages map[string]bool
		wantUpdates        int
		wantInstalled      []string
		wantNewVersions    []string
		wantCurrentVersion []string
		wantPackageNames   []string
	}{
		{
			name:    "サブパッケージ付き v2 から v3 へ自動メジャーアップ",
			targets: []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker",
				ModulePath:       "github.com/scottlz0310/mcp-docker/v2",
				InstalledVersion: "v2.46.0",
			}},
			latestVersions: map[string]string{
				"github.com/scottlz0310/mcp-docker/v2": "v2.46.0",
				"github.com/scottlz0310/mcp-docker/v3": "v3.0.0",
			},
			validMajorPackages: map[string]bool{
				"github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@v3.0.0": true,
			},
			wantUpdates:        1,
			wantInstalled:      []string{"github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@latest"},
			wantCurrentVersion: []string{"v2.46.0"},
			wantNewVersions:    []string{"v3.0.0"},
			wantPackageNames:   []string{"mcp-docker"},
		},
		{
			name:    "ルートパッケージ v1 から v2 へ自動メジャーアップ",
			targets: []string{"github.com/evilmartians/lefthook@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/evilmartians/lefthook",
				ModulePath:       "github.com/evilmartians/lefthook",
				InstalledVersion: "v1.13.6",
			}},
			latestVersions: map[string]string{
				"github.com/evilmartians/lefthook":    "v1.13.6",
				"github.com/evilmartians/lefthook/v2": "v2.2.4",
			},
			validMajorPackages: map[string]bool{
				"github.com/evilmartians/lefthook/v2@v2.2.4": true,
			},
			wantUpdates:        1,
			wantInstalled:      []string{"github.com/evilmartians/lefthook/v2@latest"},
			wantCurrentVersion: []string{"v1.13.6"},
			wantNewVersions:    []string{"v2.2.4"},
			wantPackageNames:   []string{"lefthook"},
		},
		{
			name:    "v1 から v2 を飛び越えて v3 まで一括メジャーアップ",
			targets: []string{"github.com/go-task/task/cmd/task@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/go-task/task/cmd/task",
				ModulePath:       "github.com/go-task/task",
				InstalledVersion: "v1.0.0",
			}},
			latestVersions: map[string]string{
				"github.com/go-task/task":    "v1.5.0",
				"github.com/go-task/task/v2": "v2.8.0",
				"github.com/go-task/task/v3": "v3.40.0",
			},
			validMajorPackages: map[string]bool{
				"github.com/go-task/task/v2/cmd/task@v2.8.0":  true,
				"github.com/go-task/task/v3/cmd/task@v3.40.0": true,
			},
			wantUpdates:        1,
			wantInstalled:      []string{"github.com/go-task/task/v3/cmd/task@latest"},
			wantCurrentVersion: []string{"v1.0.0"},
			wantNewVersions:    []string{"v3.40.0"},
			wantPackageNames:   []string{"task"},
		},
		{
			name:    "後継メジャーでコマンドパスが移設され不在なら採用せず現行メジャーの最新へ更新",
			targets: []string{"github.com/acme/tool/v2/cmd/tool@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/acme/tool/v2/cmd/tool",
				ModulePath:       "github.com/acme/tool/v2",
				InstalledVersion: "v2.1.0",
			}},
			latestVersions: map[string]string{
				"github.com/acme/tool/v2": "v2.2.0",
				"github.com/acme/tool/v3": "v3.0.0",
			},
			validMajorPackages: map[string]bool{
				"github.com/acme/tool/v3/cmd/tool@v3.0.0": false,
			},
			wantUpdates:        1,
			wantInstalled:      []string{"github.com/acme/tool/v2/cmd/tool@latest"},
			wantCurrentVersion: []string{"v2.1.0"},
			wantNewVersions:    []string{"v2.2.0"},
			wantPackageNames:   []string{"tool"},
		},
		{
			name:    "次メジャーがプレリリースのみの場合は昇格せず現行メジャー最新でスキップ",
			targets: []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker",
				ModulePath:       "github.com/scottlz0310/mcp-docker/v2",
				InstalledVersion: "v2.46.0",
			}},
			latestVersions: map[string]string{
				"github.com/scottlz0310/mcp-docker/v2": "v2.46.0",
				"github.com/scottlz0310/mcp-docker/v3": "v3.0.0-rc.1",
			},
			wantUpdates:   0,
			wantInstalled: nil,
		},
		{
			name:    "allow_major=false の場合は v3 があってもメジャーアップしない",
			targets: []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest"},
			cfg: config.ManagerConfig{
				config.GoConfigKeyAllowMajor: false,
			},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker",
				ModulePath:       "github.com/scottlz0310/mcp-docker/v2",
				InstalledVersion: "v2.46.0",
			}},
			latestVersions: map[string]string{
				"github.com/scottlz0310/mcp-docker/v2": "v2.46.0",
				"github.com/scottlz0310/mcp-docker/v3": "v3.0.0",
			},
			validMajorPackages: map[string]bool{
				"github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@v3.0.0": true,
			},
			wantUpdates:   0,
			wantInstalled: nil,
		},
		{
			name:    "config が v2 のままでも手動で v3 導入済みならダウングレードせずスキップ",
			targets: []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker",
				ModulePath:       "github.com/scottlz0310/mcp-docker/v3",
				InstalledVersion: "v3.0.0",
			}},
			latestVersions: map[string]string{
				"github.com/scottlz0310/mcp-docker/v3": "v3.0.0",
			},
			wantUpdates:   0,
			wantInstalled: nil,
		},
		{
			name:    "config が v1 のまま v2 導入済みで v2 の照会が失敗しても旧 v1 パスへダウングレードしない",
			targets: []string{"example.com/acme/tool@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "example.com/acme/tool/v2",
				ModulePath:       "example.com/acme/tool/v2",
				InstalledVersion: "v2.0.0",
			}},
			latestErrs: map[string]error{
				"example.com/acme/tool/v2": errors.New("proxy temporarily unavailable"),
			},
			wantUpdates:      1,
			wantInstalled:    []string{"example.com/acme/tool/v2@latest"},
			wantNewVersions:  []string{"@latest"},
			wantPackageNames: []string{"tool"},
		},
		{
			name:    "config が v1 のまま v2 導入済みで v2 の照会が空応答でも旧 v1 パスへダウングレードしない",
			targets: []string{"example.com/acme/tool@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "example.com/acme/tool/v2",
				ModulePath:       "example.com/acme/tool/v2",
				InstalledVersion: "v2.0.0",
			}},
			latestVersions: map[string]string{
				"example.com/acme/tool/v2": "",
			},
			wantUpdates:      1,
			wantInstalled:    []string{"example.com/acme/tool/v2@latest"},
			wantNewVersions:  []string{"@latest"},
			wantPackageNames: []string{"tool"},
		},
		{
			name:    "config が v2 のままで手動導入済み v3.0.0 に v3.1.0 が出たら v3 として更新",
			targets: []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker",
				ModulePath:       "github.com/scottlz0310/mcp-docker/v3",
				InstalledVersion: "v3.0.0",
			}},
			latestVersions: map[string]string{
				"github.com/scottlz0310/mcp-docker/v3": "v3.1.0",
			},
			wantUpdates:        1,
			wantInstalled:      []string{"github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@latest"},
			wantCurrentVersion: []string{"v3.0.0"},
			wantNewVersions:    []string{"v3.1.0"},
			wantPackageNames:   []string{"mcp-docker"},
		},
		{
			name:    "allow_major=false でも設定で明示した新メジャー v3 は旧 v2 導入済みでスキップせず更新対象にする",
			targets: []string{"example.com/acme/tool/v3@latest"},
			cfg: config.ManagerConfig{
				config.GoConfigKeyAllowMajor: false,
			},
			detected: []GoBinaryInfo{{
				PackagePath:      "example.com/acme/tool/v2",
				ModulePath:       "example.com/acme/tool/v2",
				InstalledVersion: "v2.1.0",
			}},
			latestVersions: map[string]string{
				"example.com/acme/tool/v2": "v2.1.0",
				"example.com/acme/tool/v3": "v3.0.0",
			},
			wantUpdates:      1,
			wantInstalled:    []string{"example.com/acme/tool/v3@latest"},
			wantNewVersions:  []string{"@latest"},
			wantPackageNames: []string{"tool"},
		},
		{
			name:    "v1 モジュール直下の通常ディレクトリ /v2/cmd/cli を設定した場合、v1 の cmd/cli と誤一致しない",
			targets: []string{"example.com/acme/tool/v2/cmd/cli@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "example.com/acme/tool/cmd/cli",
				ModulePath:       "example.com/acme/tool",
				InstalledVersion: "v1.0.0",
			}},
			latestVersions: map[string]string{
				"example.com/acme/tool": "v1.0.0",
			},
			wantUpdates:      1,
			wantInstalled:    []string{"example.com/acme/tool/v2/cmd/cli@latest"},
			wantNewVersions:  []string{"@latest"},
			wantPackageNames: []string{"cli"},
		},
		{
			name:    "サブディレクトリに /v2 を含む別コマンドには誤一致しない",
			targets: []string{"example.com/acme/tool/cmd/cli@latest"},
			detected: []GoBinaryInfo{{
				PackagePath:      "example.com/acme/tool/cmd/v2/cli",
				ModulePath:       "example.com/acme/tool",
				InstalledVersion: "v1.0.0",
			}},
			latestVersions: map[string]string{
				"example.com/acme/tool": "v1.0.0",
			},
			wantUpdates:      1,
			wantInstalled:    []string{"example.com/acme/tool/cmd/cli@latest"},
			wantNewVersions:  []string{"@latest"},
			wantPackageNames: []string{"cli"},
		},
		{
			name:    "固定バージョン target はメジャーアップ対象外",
			targets: []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@v2.46.0"},
			detected: []GoBinaryInfo{{
				PackagePath:      "github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker",
				ModulePath:       "github.com/scottlz0310/mcp-docker/v2",
				InstalledVersion: "v2.46.0",
			}},
			latestVersions: map[string]string{
				"github.com/scottlz0310/mcp-docker/v2": "v2.46.0",
				"github.com/scottlz0310/mcp-docker/v3": "v3.0.0",
			},
			wantUpdates:      1,
			wantInstalled:    []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@v2.46.0"},
			wantNewVersions:  []string{"v2.46.0"},
			wantPackageNames: []string{"mcp-docker"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := newTestGoUpdater(tt.targets, tt.detected)
			if tt.cfg != nil {
				require.NoError(t, g.Configure(tt.cfg))
			}

			g.latestModuleVersion = func(_ context.Context, modulePath string) (string, error) {
				if err, ok := tt.latestErrs[modulePath]; ok {
					return "", err
				}

				if v, ok := tt.latestVersions[modulePath]; ok {
					return v, nil
				}

				return "", errors.New("no matching versions for query \"latest\"")
			}

			g.verifyMajorPackage = func(_ context.Context, _, packagePath, version string) (bool, error) {
				return tt.validMajorPackages[packagePath+"@"+version], nil
			}

			var installed []string

			g.installGoTarget = func(_ context.Context, target string) error {
				installed = append(installed, target)
				return nil
			}

			checkRes, err := g.Check(context.Background())
			require.NoError(t, err)
			assert.Equal(t, tt.wantUpdates, checkRes.AvailableUpdates)

			if len(tt.wantPackageNames) > 0 {
				assertPackageNames(t, checkRes.Packages, tt.wantPackageNames)
			}

			if len(tt.wantNewVersions) > 0 {
				assertPackageNewVersions(t, checkRes.Packages, tt.wantNewVersions)
			}

			if len(tt.wantCurrentVersion) > 0 {
				gotCurrent := make([]string, 0, len(checkRes.Packages))
				for _, pkg := range checkRes.Packages {
					gotCurrent = append(gotCurrent, pkg.CurrentVersion)
				}

				assert.Equal(t, tt.wantCurrentVersion, gotCurrent)
			}

			updateRes, err := g.Update(context.Background(), UpdateOptions{})
			require.NoError(t, err)
			assert.Equal(t, tt.wantUpdates, updateRes.UpdatedCount)
			assert.Equal(t, tt.wantInstalled, installed)
		})
	}
}

func TestGoUpdater_MajorVersionProbe_ContextCanceled(t *testing.T) {
	g := newTestGoUpdater(
		[]string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest"},
		[]GoBinaryInfo{{
			PackagePath:      "github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker",
			ModulePath:       "github.com/scottlz0310/mcp-docker/v2",
			InstalledVersion: "v2.46.0",
		}},
	)
	g.latestModuleVersion = func(_ context.Context, modulePath string) (string, error) {
		if modulePath == "github.com/scottlz0310/mcp-docker/v2" {
			return "v2.46.0", nil
		}

		return "", context.Canceled
	}

	_, err := g.Check(context.Background())
	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestGoUpdater_Configure_AllowMajor(t *testing.T) {
	g := &GoUpdater{}
	assert.True(t, g.allowMajor(), "既定ではメジャーバージョンアップが有効")

	require.NoError(t, g.Configure(config.ManagerConfig{
		config.GoConfigKeyAllowMajor: false,
	}))
	assert.False(t, g.allowMajor())

	// nil で再設定した場合は既定値（true）に戻る
	require.NoError(t, g.Configure(nil))
	assert.True(t, g.allowMajor())

	// 不正型はエラー
	err := g.Configure(config.ManagerConfig{
		config.GoConfigKeyAllowMajor: "false",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "sys.managers.go.allow_major")
}
