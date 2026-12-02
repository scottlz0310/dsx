package main

import (
	"context"
	"strings"
	"testing"

	"github.com/scottlz0310/dsx/internal/updater"
	"github.com/spf13/cobra"
)

func TestIsSupportedDiscoverManager(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "go は対応している",
			input: "go",
			want:  true,
		},
		{
			name:  "apt は未対応",
			input: "apt",
			want:  false,
		},
		{
			name:  "空文字列は未対応",
			input: "",
			want:  false,
		},
		{
			name:  "大文字 GO は未対応（大文字小文字区別）",
			input: "GO",
			want:  false,
		},
		{
			name:  "brew は未対応",
			input: "brew",
			want:  false,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := isSupportedDiscoverManager(tc.input)
			if got != tc.want {
				t.Fatalf("isSupportedDiscoverManager(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func TestResolveDiscoverManagers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		manager string
		want    []string
		wantErr bool
	}{
		{
			name:    "空文字列は全対応マネージャを返す",
			manager: "",
			want:    supportedDiscoverManagers,
			wantErr: false,
		},
		{
			name:    "go を指定すると go のみ返す",
			manager: "go",
			want:    []string{"go"},
			wantErr: false,
		},
		{
			name:    "未対応マネージャはエラー",
			manager: "apt",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "未知の文字列はエラー",
			manager: "invalid",
			want:    nil,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := resolveDiscoverManagers(tc.manager)

			if tc.wantErr {
				if err == nil {
					t.Fatal("エラーを期待したが nil が返った")
				}
				return
			}

			if err != nil {
				t.Fatalf("予期しないエラー: %v", err)
			}

			if len(got) != len(tc.want) {
				t.Fatalf("resolveDiscoverManagers(%q) len = %d, want %d", tc.manager, len(got), len(tc.want))
			}

			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("resolveDiscoverManagers(%q)[%d] = %q, want %q", tc.manager, i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestPrintGoDiscoverResult_NoneDetected(t *testing.T) {
	result := &updater.DiscoverResult{}
	out := captureStdout(t, func() {
		printGoDiscoverResult(result)
	})

	if !strings.Contains(out, "ありませんでした") {
		t.Fatalf("出力に「ありませんでした」が含まれていない: %q", out)
	}
}

func TestPrintGoDiscoverResult_WithDetected(t *testing.T) {
	result := &updater.DiscoverResult{
		Detected: []updater.GoBinaryInfo{
			{
				BinaryName:       "gopls",
				PackagePath:      "golang.org/x/tools/gopls",
				InstalledVersion: "v0.17.1",
			},
			{
				BinaryName:  "dlv",
				PackagePath: "github.com/go-delve/delve/cmd/dlv",
				// InstalledVersion 未設定
			},
		},
	}

	out := captureStdout(t, func() {
		printGoDiscoverResult(result)
	})

	if !strings.Contains(out, "[go] 検出されたバイナリ:") {
		t.Fatalf("ヘッダーが出力に含まれていない: %q", out)
	}

	if !strings.Contains(out, "gopls") {
		t.Fatalf("gopls が出力に含まれていない: %q", out)
	}

	if !strings.Contains(out, "v0.17.1") {
		t.Fatalf("バージョンが出力に含まれていない: %q", out)
	}

	if !strings.Contains(out, "@latest") {
		t.Fatalf("@latest が出力に含まれていない: %q", out)
	}
}

func TestPrintGoDiscoverResult_WithSkipped(t *testing.T) {
	result := &updater.DiscoverResult{
		Detected: []updater.GoBinaryInfo{
			{
				BinaryName:       "gopls",
				PackagePath:      "golang.org/x/tools/gopls",
				InstalledVersion: "v0.17.1",
			},
		},
		Skipped: []updater.SkippedBinary{
			{Name: "unknown.exe", Reason: "Go モジュール情報なし"},
			{Name: "backup~", Reason: "バックアップファイル"},
		},
	}

	out := captureStdout(t, func() {
		printGoDiscoverResult(result)
	})

	if !strings.Contains(out, "スキップ:") {
		t.Fatalf("スキップセクションが出力に含まれていない: %q", out)
	}

	if !strings.Contains(out, "unknown.exe") {
		t.Fatalf("unknown.exe が出力に含まれていない: %q", out)
	}

	if !strings.Contains(out, "backup~") {
		t.Fatalf("backup~ が出力に含まれていない: %q", out)
	}
}

func TestPrintGoDiscoverResult_SkippedSectionOmittedWhenEmpty(t *testing.T) {
	result := &updater.DiscoverResult{
		Detected: []updater.GoBinaryInfo{
			{
				BinaryName:  "mytool",
				PackagePath: "github.com/foo/mytool",
			},
		},
		// Skipped は空
	}

	out := captureStdout(t, func() {
		printGoDiscoverResult(result)
	})

	if strings.Contains(out, "スキップ:") {
		t.Fatalf("スキップが 0 件なのにスキップセクションが表示されている: %q", out)
	}
}

func TestResolveDiscoverManagers_ErrorMessage(t *testing.T) {
	t.Parallel()

	// エラーメッセージに未対応マネージャ名が含まれることを確認
	_, err := resolveDiscoverManagers("brew")
	if err == nil {
		t.Fatal("未対応マネージャでエラーが返らなかった")
	}

	if !strings.Contains(err.Error(), "brew") {
		t.Fatalf("エラーメッセージにマネージャ名「brew」が含まれていない: %q", err.Error())
	}
}

func TestDiscoverManager_UnsupportedManagerReturnsError(t *testing.T) {
	t.Parallel()

	err := discoverManager(context.Background(), "apt", false, false)
	if err == nil {
		t.Fatal("未対応マネージャでエラーが返らなかった")
	}

	if !strings.Contains(err.Error(), "apt") {
		t.Fatalf("エラーメッセージに「apt」が含まれていない: %q", err.Error())
	}
}

// TestPrintGoDiscoverResult_InstalledVersionEmpty は InstalledVersion が空の場合に
// バージョン表記が省略されることを確認します。
func TestPrintGoDiscoverResult_InstalledVersionEmpty(t *testing.T) {
	result := &updater.DiscoverResult{
		Detected: []updater.GoBinaryInfo{
			{
				BinaryName:  "mytool",
				PackagePath: "github.com/foo/mytool",
				// InstalledVersion は空
			},
		},
	}

	out := captureStdout(t, func() {
		printGoDiscoverResult(result)
	})

	if strings.Contains(out, "インストール済み:") {
		t.Fatalf("バージョン未設定なのに「インストール済み:」が表示されている: %q", out)
	}

	if !strings.Contains(out, "github.com/foo/mytool@latest") {
		t.Fatalf("UpdateTarget の出力 %q が含まれていない: %q", "github.com/foo/mytool@latest", out)
	}
}

func TestPackagePathFrom(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "@latest あり",
			input: "golang.org/x/tools/gopls@latest",
			want:  "golang.org/x/tools/gopls",
		},
		{
			name:  "@バージョン固定あり",
			input: "golang.org/x/tools/gopls@v0.16.0",
			want:  "golang.org/x/tools/gopls",
		},
		{
			name:  "@ なし",
			input: "golang.org/x/tools/gopls",
			want:  "golang.org/x/tools/gopls",
		},
		{
			name:  "空文字列",
			input: "",
			want:  "",
		},
		{
			name:  "@ のみ",
			input: "@latest",
			want:  "",
		},
		{
			name:  "複数 @ は最後の @ で分割",
			input: "example.com/user@host/pkg@v1.0.0",
			want:  "example.com/user@host/pkg",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := packagePathFrom(tc.input)
			if got != tc.want {
				t.Fatalf("packagePathFrom(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestMergeGoTargets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		existing     []string
		detected     []updater.GoBinaryInfo
		wantToAdd    []string
		wantReplaced []goTargetReplacement
		wantMerged   []string
		wantSkipped  int
	}{
		{
			name:        "既存なし・検出なし",
			existing:    nil,
			detected:    nil,
			wantToAdd:   nil,
			wantMerged:  nil,
			wantSkipped: 0,
		},
		{
			name:     "既存なし・検出あり",
			existing: nil,
			detected: []updater.GoBinaryInfo{
				{PackagePath: "golang.org/x/tools/gopls"},
				{PackagePath: "github.com/go-delve/delve/cmd/dlv"},
			},
			wantToAdd:   []string{"golang.org/x/tools/gopls@latest", "github.com/go-delve/delve/cmd/dlv@latest"},
			wantMerged:  []string{"golang.org/x/tools/gopls@latest", "github.com/go-delve/delve/cmd/dlv@latest"},
			wantSkipped: 0,
		},
		{
			name:     "既存あり・重複なし",
			existing: []string{"github.com/fatih/gomodifytags@latest"},
			detected: []updater.GoBinaryInfo{
				{PackagePath: "golang.org/x/tools/gopls"},
			},
			wantToAdd:   []string{"golang.org/x/tools/gopls@latest"},
			wantMerged:  []string{"github.com/fatih/gomodifytags@latest", "golang.org/x/tools/gopls@latest"},
			wantSkipped: 0,
		},
		{
			name:     "既存あり・全重複",
			existing: []string{"golang.org/x/tools/gopls@latest"},
			detected: []updater.GoBinaryInfo{
				{PackagePath: "golang.org/x/tools/gopls"},
			},
			wantToAdd:   nil,
			wantMerged:  []string{"golang.org/x/tools/gopls@latest"},
			wantSkipped: 1,
		},
		{
			name:     "既存が固定バージョン・検出は @latest → 重複として skip",
			existing: []string{"golang.org/x/tools/gopls@v0.16.0"},
			detected: []updater.GoBinaryInfo{
				{PackagePath: "golang.org/x/tools/gopls"},
			},
			wantToAdd:   nil,
			wantMerged:  []string{"golang.org/x/tools/gopls@v0.16.0"},
			wantSkipped: 1,
		},
		{
			name:     "既存が v2@latest・検出が v3 → 新メジャーへ置換",
			existing: []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest"},
			detected: []updater.GoBinaryInfo{
				{
					ModulePath:  "github.com/scottlz0310/mcp-docker/v3",
					PackagePath: "github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker",
				},
			},
			wantToAdd: nil,
			wantReplaced: []goTargetReplacement{{
				Old: "github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest",
				New: "github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@latest",
			}},
			wantMerged:  []string{"github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@latest"},
			wantSkipped: 0,
		},
		{
			name:     "既存が v3@latest・検出が v2 → 既存の方が新しいためダウングレード置換せず skip",
			existing: []string{"github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@latest"},
			detected: []updater.GoBinaryInfo{
				{
					ModulePath:  "github.com/scottlz0310/mcp-docker/v2",
					PackagePath: "github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker",
				},
			},
			wantToAdd:   nil,
			wantMerged:  []string{"github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@latest"},
			wantSkipped: 1,
		},
		{
			name:     "既存が固定バージョン v2@v2.46.0・検出が v3 → 固定バージョン保護で skip",
			existing: []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@v2.46.0"},
			detected: []updater.GoBinaryInfo{
				{
					ModulePath:  "github.com/scottlz0310/mcp-docker/v3",
					PackagePath: "github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker",
				},
			},
			wantToAdd:   nil,
			wantMerged:  []string{"github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@v2.46.0"},
			wantSkipped: 1,
		},
		{
			name:     "通常サブディレクトリ /cmd/v2/cli は /cmd/cli と別コマンド扱いで置換せず追加",
			existing: []string{"example.com/acme/tool/cmd/cli@latest"},
			detected: []updater.GoBinaryInfo{
				{
					ModulePath:  "example.com/acme/tool",
					PackagePath: "example.com/acme/tool/cmd/v2/cli",
				},
			},
			wantToAdd:   []string{"example.com/acme/tool/cmd/v2/cli@latest"},
			wantMerged:  []string{"example.com/acme/tool/cmd/cli@latest", "example.com/acme/tool/cmd/v2/cli@latest"},
			wantSkipped: 0,
		},
		{
			name:     "部分重複",
			existing: []string{"golang.org/x/tools/gopls@latest"},
			detected: []updater.GoBinaryInfo{
				{PackagePath: "golang.org/x/tools/gopls"},
				{PackagePath: "github.com/go-delve/delve/cmd/dlv"},
			},
			wantToAdd:   []string{"github.com/go-delve/delve/cmd/dlv@latest"},
			wantMerged:  []string{"golang.org/x/tools/gopls@latest", "github.com/go-delve/delve/cmd/dlv@latest"},
			wantSkipped: 1,
		},
		{
			name:     "PackagePath 空の検出はスキップ",
			existing: nil,
			detected: []updater.GoBinaryInfo{
				{PackagePath: ""},
			},
			wantToAdd:   nil,
			wantMerged:  nil,
			wantSkipped: 0,
		},
		{
			name:     "detected 側に同一 PackagePath が複数 → 重複を除外して 1 件のみ追加",
			existing: nil,
			detected: []updater.GoBinaryInfo{
				{PackagePath: "golang.org/x/tools/gopls"},
				{PackagePath: "golang.org/x/tools/gopls"},
			},
			wantToAdd:   []string{"golang.org/x/tools/gopls@latest"},
			wantMerged:  []string{"golang.org/x/tools/gopls@latest"},
			wantSkipped: 1,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mergeGoTargets(tc.existing, tc.detected)

			if got.SkippedCount != tc.wantSkipped {
				t.Fatalf("skippedCount = %d, want %d", got.SkippedCount, tc.wantSkipped)
			}

			if len(got.Added) != len(tc.wantToAdd) {
				t.Fatalf("toAdd len = %d, want %d (got=%v, want=%v)", len(got.Added), len(tc.wantToAdd), got.Added, tc.wantToAdd)
			}

			for i := range got.Added {
				if got.Added[i] != tc.wantToAdd[i] {
					t.Fatalf("toAdd[%d] = %q, want %q", i, got.Added[i], tc.wantToAdd[i])
				}
			}

			if len(got.Replaced) != len(tc.wantReplaced) {
				t.Fatalf("replaced len = %d, want %d (got=%v, want=%v)", len(got.Replaced), len(tc.wantReplaced), got.Replaced, tc.wantReplaced)
			}

			for i := range got.Replaced {
				if got.Replaced[i] != tc.wantReplaced[i] {
					t.Fatalf("replaced[%d] = %+v, want %+v", i, got.Replaced[i], tc.wantReplaced[i])
				}
			}

			if len(got.Merged) != len(tc.wantMerged) {
				t.Fatalf("merged len = %d, want %d (got=%v, want=%v)", len(got.Merged), len(tc.wantMerged), got.Merged, tc.wantMerged)
			}

			for i := range got.Merged {
				if got.Merged[i] != tc.wantMerged[i] {
					t.Fatalf("merged[%d] = %q, want %q", i, got.Merged[i], tc.wantMerged[i])
				}
			}
		})
	}
}

func TestPrintGoApplyDryRun_NoAdditions(t *testing.T) {
	out := captureStdout(t, func() {
		printGoApplyDryRun(&goTargetsMergeResult{SkippedCount: 2}, "/home/user/.config/dsx/config.yaml", true)
	})

	if !strings.Contains(out, "[dry-run]") {
		t.Fatalf("[dry-run] ラベルが含まれていない: %q", out)
	}

	if !strings.Contains(out, "追加対象なし") {
		t.Fatalf("「追加対象なし」が含まれていない: %q", out)
	}

	if !strings.Contains(out, "スキップ: 2 件") {
		t.Fatalf("スキップ件数が含まれていない: %q", out)
	}
}

func TestPrintGoApplyDryRun_WithAdditions(t *testing.T) {
	toAdd := []string{
		"golang.org/x/tools/gopls@latest",
		"github.com/go-delve/delve/cmd/dlv@latest",
	}

	out := captureStdout(t, func() {
		printGoApplyDryRun(&goTargetsMergeResult{
			Added:        toAdd,
			SkippedCount: 1,
		}, "/home/user/.config/dsx/config.yaml", true)
	})

	if !strings.Contains(out, "+ golang.org/x/tools/gopls@latest") {
		t.Fatalf("追加エントリが含まれていない: %q", out)
	}

	if !strings.Contains(out, "+ github.com/go-delve/delve/cmd/dlv@latest") {
		t.Fatalf("追加エントリが含まれていない: %q", out)
	}

	if !strings.Contains(out, "スキップ: 1 件") {
		t.Fatalf("スキップ件数が含まれていない: %q", out)
	}
}

func TestPrintGoApplyDryRun_WithReplacements(t *testing.T) {
	out := captureStdout(t, func() {
		printGoApplyDryRun(&goTargetsMergeResult{
			Replaced: []goTargetReplacement{{
				Old: "github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest",
				New: "github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@latest",
			}},
		}, "/home/user/.config/dsx/config.yaml", true)
	})

	if !strings.Contains(out, "~ github.com/scottlz0310/mcp-docker/v2/cmd/mcp-docker@latest -> github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@latest") {
		t.Fatalf("置換エントリが含まれていない: %q", out)
	}
}

func TestPrintGoApplyDryRun_ConfigNotExist(t *testing.T) {
	out := captureStdout(t, func() {
		printGoApplyDryRun(&goTargetsMergeResult{
			Added: []string{"golang.org/x/tools/gopls@latest"},
		}, "/home/user/.config/dsx/config.yaml", false)
	})

	if !strings.Contains(out, "新規作成") {
		t.Fatalf("新規作成メッセージが含まれていない: %q", out)
	}
}

func TestPrintGoApplyDryRun_CommentLossWarning(t *testing.T) {
	// fileExists=true のとき警告が表示される
	out := captureStdout(t, func() {
		printGoApplyDryRun(&goTargetsMergeResult{}, "/home/user/.config/dsx/config.yaml", true)
	})

	if !strings.Contains(out, "コメントは書き込み時に保持されません") {
		t.Fatalf("コメント喪失警告が含まれていない: %q", out)
	}
}

func TestPrintGoApplyDryRun_CommentLossWarningOmittedWhenNewFile(t *testing.T) {
	// fileExists=false（新規作成）のときは警告を表示しない
	out := captureStdout(t, func() {
		printGoApplyDryRun(&goTargetsMergeResult{}, "/home/user/.config/dsx/config.yaml", false)
	})

	if strings.Contains(out, "コメントは書き込み時に保持されません") {
		t.Fatalf("新規作成なのにコメント喪失警告が表示されている: %q", out)
	}
}

func TestRunSysDiscover_DryRunFlag(t *testing.T) {
	t.Run("--dry-run 単独はエラー", func(t *testing.T) {
		prev, prevApply := sysDiscoverDryRun, sysDiscoverApply
		defer func() { sysDiscoverDryRun, sysDiscoverApply = prev, prevApply }()

		sysDiscoverDryRun = true
		sysDiscoverApply = false

		cmd := &cobra.Command{}

		err := runSysDiscover(cmd, nil)
		if err == nil {
			t.Fatal("--dry-run 単独でエラーが返らなかった")
		}

		if !strings.Contains(err.Error(), "--dry-run は --apply と組み合わせて使用してください") {
			t.Fatalf("エラーメッセージが期待値と異なる: %q", err.Error())
		}
	})

	t.Run("--apply --dry-run は dry-run 単独エラーにならない", func(t *testing.T) {
		prev, prevApply, prevMgr := sysDiscoverDryRun, sysDiscoverApply, sysDiscoverManager
		defer func() {
			sysDiscoverDryRun, sysDiscoverApply, sysDiscoverManager = prev, prevApply, prevMgr
		}()

		sysDiscoverDryRun = true
		sysDiscoverApply = true
		sysDiscoverManager = "invalid_test_manager"

		cmd := &cobra.Command{}

		err := runSysDiscover(cmd, nil)
		if err == nil {
			t.Fatal("未対応マネージャでエラーが返らなかった")
		}

		if strings.Contains(err.Error(), "--dry-run は --apply と組み合わせて使用してください") {
			t.Fatalf("--apply --dry-run で dry-run 単独エラーが返された: %q", err.Error())
		}
	})
}
