# dsx

dsx は、開発環境の運用作業を統合・一元化するためのクロスプラットフォーム CLI ツールです。
既存の `sysup` および `Setup-Repository` を置き換え、Bitwarden を利用した環境変数注入の自動化を目指します。

## 🚀 目的

- **運用の統合**: リポジトリ管理、システム更新、セキュアな環境変数注入を単一の CLI に集約します。
- **技術スタックの刷新**: Go 言語を採用し、安定性、配布の容易さ、信頼性の高い並列実行を実現します。
- **体験の向上**: 日本語によるインタラクティブな設定ウィザードや、安定した並列制御を提供します。

## 🛠 技術スタック

- **言語**: Go
- **CLI フレームワーク**: Cobra
- **設定**: YAML + Viper (または独自実装)
- **インタラクティブ UI**: Survey (ウィザード) / Bubble Tea (TUI)
- **並列制御**: errgroup + semaphore

## 📦 インストール

### 前提ツール

- Go 1.26 以上
- `git`
- `gh` (GitHub CLI, `repo` 系運用時に推奨)
- `bw` (Bitwarden CLI, `env` 運用時に推奨)

### インストール方法（推奨: GitHub Releases）

[Releases ページ](https://github.com/scottlz0310/dsx/releases) からお使いの OS 向けのバイナリをダウンロードして PATH に配置してください。

```bash
# 例: Linux amd64（v0.10.2 の場合）
curl -Lo dsx.tar.gz https://github.com/scottlz0310/dsx/releases/download/v0.10.2/dsx_0.10.2_linux_amd64.tar.gz
tar xzf dsx.tar.gz
sudo mv dsx /usr/local/bin/
```

### Windows でのインストール（MSIX）

PowerShell で次のワンライナーを実行してください。署名証明書を
`LocalMachine\TrustedPeople` に信頼登録した後、`.appinstaller` 経由で
MSIX 版を現在のユーザーへインストールします。証明書が未登録の場合だけ
UAC が表示されます。

```powershell
iex ([Text.Encoding]::UTF8.GetString((iwr -UseBasicParsing https://github.com/scottlz0310/dsx/releases/latest/download/install.ps1).Content).TrimStart([char]0xFEFF))
```

`go install` 版の `~/go/bin/dsx.exe` が残っている場合は警告が表示されます。
MSIX 版の導入後に旧ファイルを削除し、`dsx config init` を再実行してください。

### インストール方法（go install）

> **Windows では非サポート**: Windows では `go install` による導入と、`dsx self-update` による `go install` 経由の更新をサポートしません（Linux / macOS は従来通り）。
> Windows では MSIX 版を使用してください。MSIX 版は `.appinstaller` により自動更新され、`dsx self-update` は更新方法を案内するのみです。
> `go install` 版から移行する場合は、MSIX 版を導入した後に `~/go/bin/dsx.exe` を削除し、`dsx config init` を再実行してシェル連携スクリプトを再生成してください。

```bash
go install github.com/scottlz0310/dsx/cmd/dsx@latest
```

`$GOPATH/bin`（通常は `~/go/bin`）に `dsx` が配置されます。  
PATH未設定の場合は、シェルの設定ファイルに追加してください。

`dsx --version` は、`-ldflags` 未注入ビルド時でもモジュールのビルド情報からバージョン表示を試みます。
```bash
export PATH="$HOME/go/bin:$PATH"
```

### ローカルビルドで使う場合

```bash
git clone https://github.com/scottlz0310/dsx.git
cd dsx
go build -o dist/dsx ./cmd/dsx
./dist/dsx --help
```

### 初期設定

初回セットアップでは、まず設定ファイルを生成してください。
`config init` で指定した `repo.root` が未存在の場合は、作成確認が表示されます（拒否時はそのまま終了します）。
`gh auth login` 済みの環境では、`config init` の GitHub オーナー名入力が自動補完されます（必要に応じて組織名へ変更可能）。
既存の `config.yaml` がある場合、`config init` は現在値を初期値として再編集できます。

```bash
dsx config init
dsx doctor
```

### シェル連携（自動設定）

`dsx config init` では、シェル起動時に `~/.config/dsx/init.bash`（zshは `init.zsh`）を読み込む設定を
`~/.bashrc` / `~/.zshrc` に自動追記できます。

PowerShell の場合は、`~/.config/dsx/init.ps1` を `$PROFILE`（例: `Microsoft.PowerShell_profile.ps1`）に自動追記できます。
反映するには `. $PROFILE` を実行してください。

```bash
# 反映確認（bash）
grep -n ">>> dsx >>>" ~/.bashrc
source ~/.bashrc

# 関数確認
type dsx-env
type dsx-run
```

- `dsx-env`: Bitwarden を自動アンロックし、`env:` 項目を現在のシェルへ読み込み（1コマンドで完結）
- `dsx-sys`: `dsx sys update`（システム更新）
- `dsx-repo`: `dsx repo update`（リポジトリ更新）
- `dsx-run`: `dsx run`（全部実行）

`dsx-sys` / `dsx-repo` / `dsx-run` は Bitwarden をアンロックしません。シークレットが要るときだけ、先に `dsx-env` を実行してください。

`dsx` バイナリの配置先を変更した場合は、`dsx config init` を再実行してシェル連携スクリプトを再生成してください。

## 🗑 アンインストール

`dsx config uninstall` は **シェル設定から dsx のマーカーブロックを削除するだけ** です（バイナリや設定ファイルは削除しません）。

### 1. シェル連携の解除（推奨）

`config init` が追記した `# >>> dsx >>>` / `# <<< dsx <<<` のブロックを削除します。

```bash
dsx config uninstall
```

注意:
- `dsx config uninstall` は「いま実行しているシェル」を自動判定して削除します。bash/zsh/PowerShell それぞれで解除したい場合は、そのシェルから実行してください。
- 解除後はシェルを再起動するか、設定を再読み込みしてください（例: bash/zsh は `source ~/.bashrc`、PowerShell は `. $PROFILE`）。

### 2. 設定ファイル・生成ファイルの削除（任意）

- 設定ファイル: `~/.config/dsx/config.yaml`
- シェル連携スクリプト: `~/.config/dsx/init.bash` / `init.zsh` / `init.ps1`

完全に削除する場合は、`~/.config/dsx` ディレクトリごと削除してください。

```bash
rm -rf ~/.config/dsx
```

**PowerShell:**
```powershell
Remove-Item -Recurse -Force (Join-Path $HOME '.config/dsx') -ErrorAction SilentlyContinue
```

### 3. dsx バイナリの削除

#### go install でインストールした場合

`dsx` の実体パスを確認して削除します。

```bash
command -v dsx
rm -f "$(command -v dsx)"
```

**PowerShell:**
```powershell
(Get-Command dsx).Source
Remove-Item -Force (Get-Command dsx).Source
```

補足:
- `dsx` が PATH 上で見つからない場合は、通常 `$(go env GOPATH)/bin`（または `go env GOBIN` が設定されている場合はそのディレクトリ）にあります。

#### ローカルビルドで使っていた場合

`dist/dsx`（または配置先のバイナリ）を削除してください。

## 📋 コマンド一覧

### メインコマンド
```
dsx --version      # バージョン表示
dsx run           # 日次の統合タスクを実行（システム更新→リポジトリ更新。Bitwarden は使わない）
dsx run -n        # ドライラン（sys/repo に伝播）
dsx run --root ~/src  # repo update の対象 root を一時的に上書き（sys には影響しない）
dsx run --tui     # TUI 進捗表示を有効化（sys/repo に伝播）
dsx run --events-file events.jsonl  # 機械可読なイベントと要約（sys/repo で 1 つのファイルを共有）
dsx doctor        # 依存ツール（git, bw等）と環境設定の診断
```

### システム更新 (`sys`)
```
dsx sys update    # パッケージマネージャで一括更新
dsx sys update -n # ドライラン（計画のみ表示）
dsx sys update -j 4 # 4並列で更新
dsx sys update --tui # Bubble Teaで進捗を表示
dsx sys update --no-tui # TUIを無効化（設定より優先）
dsx sys update --log-file sys.log  # 実行ログをファイルに保存
dsx sys update --events-file events.jsonl  # 機械可読なイベント（JSON Lines）と要約をファイルに保存
dsx sys list      # 利用可能なパッケージマネージャを一覧表示
dsx sys snapshot --output dsx-tools.yaml # グローバルツール構成を保存
dsx sys discover              # インストール済み Go バイナリを検出し go.targets 追加候補を表示
dsx sys discover --manager go # Go バイナリのみスキャン
```

**対応パッケージマネージャ**: apt, brew, go, npm, pnpm, bun, nvm, snap, flatpak, fwupdmgr, pipx, cargo, uv, rustup, gem, winget, scoop

`sys snapshot` は `sys.enable` や `go.targets` に関係なく、利用可能な Go / npm / pnpm / pipx / uv / Cargo / RubyGems / winget のインストール済みツールを収集します。更新・インストールは行いません。未対応と未導入は区別して表示し、取得・解析・検証に1件でも失敗するとファイルを保存せず、終了コード `1` を返します。利用可能な対応マネージャがない場合もエラーです。対応マネージャにツールがない場合は空一覧を保存します。

```shell
dsx sys snapshot --output dsx-tools.yaml
dsx sys snapshot --output dsx-tools.yaml --force # 既存ファイルの上書きを明示的に許可
```

出力先の既定値は `dsx-tools.yaml` です。既存ファイルは `--force` なしでは上書きしません。保存先の親ディレクトリは事前に用意してください。全体のタイムアウトは `control.timeout`（未設定時は10分）で、`--timeout 2m` の指定を優先します。

```yaml
version: 1
tools:
  go:
    - package: golang.org/x/tools/gopls
      version: v0.20.0
  uv:
    - package: ruff
      version: 0.12.0
  winget:
    - package: Git.Git
      version: 2.51.0
      source: winget
```

`version: 1` が保存形式のバージョンです。全マネージャで `package` を識別子に使い、winget には表示名ではなく Package ID を保存します。マネージャ名・識別子・バージョン・source で安定ソートし、日時や端末情報は含めません。CLI の生データから必要なフィールドだけを取り出し、認証情報・取得元 URL・ローカルパスは保存しません。識別子などに URL やパスが混入した場合はエラーにします。

生成後は、不要なアプリや標準 gem などを手動で削除し、必要な項目の追加・バージョン変更を行って Git などで管理してください。このファイルは再構築への入力となる宣言的な manifest です。復元計画は `sys restore --dry-run` で確認できます。実際の復元は `sys restore`（`--dry-run` なし）で実行できます。

取得範囲と制約:

- Go は既存の `sys discover` と同じ `$GOBIN` / `$GOPATH/bin` / `~/go/bin` の検出を使用します。モジュール情報のないファイルやバックアップは対象外です。開発ビルドなどで版が不明な場合は `version` を省略します。
- npm / pnpm はグローバルの直接依存、pipx は各環境の主パッケージを保存します。推移的依存や pipx の追加注入パッケージは含みません。
- Cargo / uv / pipx のローカル・VCS インストールもパッケージ名と版のみを保存し、元の取得経路や追加オプションは保存しません。npm / pnpm のリンクなどで版を取得できない項目はエラーです。
- RubyGems は導入済みの全バージョンを保存します。プラットフォーム違いの同名・同バージョンは1項目にまとめます。
- winget は `winget export --include-versions` の結果を正規化します。source と照合できないアプリは winget 自体の export 対象外です。source の URL や定義は保存しません。版が不明、または `> ...` / `< ...` の概算版の場合は `version` を省略し、固定できなかった件数を表示します。

`sys restore --file dsx-tools.yaml --dry-run` は manifest と現在の構成を比較し、「導入済み」「追加候補」「解決不能」を表示します。予定コマンドは実行ファイル・引数の配列として表示するだけで、インストール・更新・削除は実行しません。`--dry-run` を省略すると、「追加候補」だけをインストールします（Phase 3）。`--file` の既定値は `dsx-tools.yaml`、タイムアウトは `control.timeout`（未設定時は10分）、`--timeout` の明示指定を優先します。

```shell
dsx sys restore --file dsx-tools.yaml --dry-run
dsx sys restore --file dsx-tools.yaml --dry-run --timeout 2m
dsx sys restore --file dsx-tools.yaml   # 追加候補をインストール
```

- 復元実行（`--dry-run` なし）は「追加候補」だけを順にインストールします。既存ツールの削除・ダウングレードは行わず、解決不能な項目が1件でもあるときは何も実行しません。一部のインストールが失敗しても残りは続行し、最後にマネージャ・パッケージ付きで失敗を報告して終了コード1で終了します。 実行時の標準入力は空のため、winget は `--disable-interactivity` と、ソース・パッケージの同意フラグ付きでインストールします。
- スキーマ版・フィールド・識別子を検証し、未知フィールド、重複キー、複数の YAML 文書、URL・ローカルパスなどを含む不正な manifest は照会前に拒否します。
- `sys.enable` に依存せず、manifest にあるマネージャだけを読み取ります。未導入のマネージャや対象 OS 外（winget は Windows 専用）は解決不能とし、マネージャ自体は導入しません。
- 指定版・source が既存構成と一致すれば変更しません。版を省略した項目は、既存の版を維持します。既存の版・source が異なる場合は自動変更せず解決不能です。RubyGems の異なる版は併存できるため、未導入の版を追加候補にできます。
- 同じパッケージへの矛盾した版・source 指定は解決不能です（RubyGems の複数版指定を除く）。同一項目の重複は除去し、マネージャ・識別子順で安定表示します。
- 不足分は提供版を照会し、明示された版がない場合や、PyPI / crates.io で撤回版しかない場合は解決不能とします。指定版を別の版に置き換えません。版を省略した不足分は照会時の提供版を予定コマンドに固定します。winget の版省略時だけは、未固定であることを明示します。
- 解決不能な項目も一覧に残し、1件でもあれば終了コード `1` を返します。取得・通信エラーを空一覧として扱わず、キャンセル・タイムアウトも失敗にします。

提供版・互換性の確認範囲:

| マネージャ | 照会先・確認内容 |
|---|---|
| Go | 公開 `proxy.golang.org` のモジュール版メタデータ。パッケージの最長の接頭辞からモジュールを探し、404/410 の場合のみ親を照会 |
| npm / pnpm | 各 CLI の `view`（現在のレジストリ設定を使用）。指定版・宣言された `os` / `cpu` 条件を検証。pnpm のグローバル一覧・照会では作業ディレクトリの packageManager pin による本体の自動導入を抑止 |
| pipx / uv | 公開 PyPI JSON API。版と、撤回されていない配布ファイルの存在を確認。予定コマンドの index は PyPI を明示 |
| Cargo | 公開 crates.io sparse index。版と撤回状態を確認。未固定時は最新の安定版を選び、予定コマンドは crates-io と完全一致の版条件を明示 |
| RubyGems | 公開 RubyGems.org API。提供版を確認し、予定コマンドに source を明示 |
| winget | `winget show --id ... --exact`。指定した source・版を照会し、不在・照合不能を解決不能として報告 |

これはメタデータから作る復元計画です。Go のコマンドパッケージの存在・ビルド成功、各言語の実行環境バージョン、依存関係、ネイティブライブラリ、Python の wheel と OS / CPU の対応など、実インストールに必要なすべての条件は検証しません。追加候補にも未検証の範囲を表示します。Go / Python / Cargo / RubyGems の独自・非公開レジストリの照会には現段階では対応しません。CLI により照会用キャッシュや診断ログが作成される場合があります。読み込んだ manifest やプロジェクトの設定・lockfile は変更しません。

`sys update` は `--jobs / -j` で並列数を指定できます（未指定時は `config.yaml` の `control.concurrency` を使用）。
`apt` はパッケージロック競合を避けるため、依存関係ルールとして単独実行されます。
`ui.tui=true` を設定すると、`--tui` なしでも Bubble Tea ベースの進捗UI（マルチ進捗バー・リアルタイムログ・失敗ハイライト）を既定で有効化できます。
コマンド単位で上書きしたい場合は `--tui` / `--no-tui` を使用します。
`apt` / `snap` など sudo が必要な更新は、単独フェーズ・並列フェーズの開始前に `sudo -v` で事前認証を確認します。
`snapd unavailable` の環境では `snap` を利用不可として自動スキップします。
`sys.enable` に未インストールのマネージャが含まれている場合は、警告を表示してスキップし、利用可能なマネージャのみ継続実行します。

`sys update` は対応マネージャについて「マネージャ本体更新フェーズ」→「通常更新フェーズ」の順に実行します。
たとえば `uv` は `uv self update` で uv 本体を確認・更新してから、通常更新フェーズで `uv tool upgrade --all` を実行します。
`uv self update` が利用できないインストール経路では、uv 本体更新はスキップし、通常更新フェーズを継続します。
Windows では、実行中の `uv.exe` / `uvx.exe` を置き換えられないため、`uvx` で常駐するツール（MCP サーバー等）が動いていると、uv 本体の更新は失敗にせずスキップし（`in_use`）、更新が残っていることとその版を表示します。終了コードは 0 です。実行中のプロセスを終了してから、`dsx sys update` を再実行してください。通常更新フェーズ（`uv tool upgrade --all`）は継続します。
`bun` は Bun 管理のインストールでは `bun upgrade` で本体を更新してから、`bun update -g --latest` でグローバルパッケージを latest まで更新します。
Homebrew / Scoop 管理下または所有元を安全に判定できない Bun は本体更新をスキップし、グローバルパッケージ更新のみ継続します。
Bun updater は Homebrew / Scoop による本体更新との競合を避けるため、通常更新の並列フェーズより先に単独実行します。
`dsx` 本体はこのフェーズでは更新せず、従来通り `dsx self-update` で扱います。
`pnpm` は本体を確認・更新してから、グローバルパッケージを更新します。自己更新の候補確認は prerelease を含む SemVer 順序で読み取り専用に行い、DryRun では本体を更新しません。通常は `pnpm self-update` を使いますが、NVM for Windows v2 の Shim mode では選択中 Node.js の `npm install --global pnpm@<検出した版>` と `nvm reshim` で更新し、更新後の版を確認します。どちらの経路も呼び出し元の作業ディレクトリを保ち、プロジェクトの `packageManager` pin や lockfile を変更しません。
`pnpm` のグローバル更新は `pnpm update -g --latest` を使用し、version range に制限されず latest まで更新します。

Go updater は `go.targets` のうち `@latest` 対象について、インストール済みバイナリの module 情報と `go list -m -json <module>@latest` を best-effort で比較します。
すでに最新版の Go ツールは `go install` をスキップし、判定不能なツールや固定バージョン target は従来通り安全側で `go install` を実行します。
既定（`allow_major: true`）では Go Modules の Semantic Import Versioning（`/v2`, `/v3` 等）に従う後継メジャーバージョンの安定版も自動探索し、新しいメジャーバージョンがあれば実行時に最新メジャーのパスへ解決して更新します（`sys update` 自体は `config.yaml` を書き換えません）。手動で新メジャーを導入済みの場合でも旧メジャーへのダウングレードは行わず、更新成功後や最新スキップ時に `config.yaml` の `go.targets` とメジャーバージョンの乖離がある場合は `dsx sys discover --apply` の実行を案内します。メジャーバージョンアップを抑止したい場合は `sys.managers.go.allow_major: false` を指定します（`dsx config validate` で型や未知キーを検証できます）。

```yaml
sys:
  managers:
    go:
      allow_major: true  # 既定: true（/v2, /v3 等の安定版メジャーバージョンアップへ自動追従）
      targets:
        - github.com/scottlz0310/mcp-docker/v3/cmd/mcp-docker@latest
```

`go.targets` に `github.com/scottlz0310/dsx/cmd/dsx` が含まれる場合、Go updater では dsx 本体を更新しません。
dsx 本体が最新版なら非エラーでスキップし、新しい dsx バージョンがある場合は `dsx self-update` を案内します。

Cargo updater は `cargo-install-update` を使用してパッケージを一括更新します。既定で Git リポジトリ由来のパッケージも更新対象（`-g`）に含めます。`--tag` 指定で導入したパッケージも既定ブランチの最新コミットへ追従するため、対象から外したい場合や `--locked` を付けたい場合は `config.yaml` の `sys.managers.cargo` で制御できます（`dsx config validate` で型や未知キーを検証できます）。`locked: true` には `cargo-update` v14.1.0 以上が必要で、未満のバージョンが検出された場合は更新前に `cargo install cargo-update` によるアップグレード案内エラーを返します。Windows で更新が失敗した場合は、`$CARGO_HOME/bin` 配下の実行中プロセスを検出したときのみ原因の補足メッセージをエラーに付与します。

```yaml
sys:
  managers:
    cargo:
      git: true      # 既定: true（-g を付与し Git 由来パッケージも更新対象に含める）
      locked: false  # 既定: false（true で --locked を付与。cargo-update v14.1.0 以上が必要）
```

### リポジトリ管理 (`repo`)
```
dsx repo update       # 管理下リポジトリを更新（fetch + pull --rebase）
dsx repo update -j 4  # 4並列で更新
dsx repo update -n    # ドライラン（計画のみ表示）
dsx repo update --tui # Bubble Teaで進捗を表示
dsx repo update --no-tui # TUIを無効化（設定より優先）
dsx repo update --log-file update.log  # 実行ログをファイルに保存
dsx repo update --events-file events.jsonl  # 機械可読なイベント（JSON Lines）と要約をファイルに保存
dsx repo update --submodule      # submodule更新を強制有効化（設定値を上書き）
dsx repo update --no-submodule   # submodule更新を強制無効化（設定値を上書き）
dsx repo list         # 管理下リポジトリの一覧と状態を表示（Ahead/Behind を含む）
dsx repo list --root ~/src # ルートを上書きして一覧表示
dsx repo cleanup      # マージ済みローカルブランチを整理
dsx repo cleanup -n   # DryRun（削除計画のみ表示）
dsx repo branch-clean # 不要ブランチを対話形式で選択して整理
dsx repo branch-clean -n --no-fetch # 候補表示のみ（fetch を省略）
dsx repo branch-clean -y # MERGED / STALE-REF を確認なしで自動整理
```

`repo list` は `config.yaml` の `repo.root` 配下をスキャンし、状態を表示します。
状態は `クリーン` / `ダーティ` / `未プッシュ` / `追跡なし` です。`Ahead` / `Behind` の件数も併記されます。
`repo update` は `fetch --all`、`pull --rebase`、必要に応じて `submodule update` を実行します。
`repo.github.owner` が設定されている場合は、GitHub 一覧との差分を確認し、
`repo.root` 配下で不足しているリポジトリを `git clone` してから更新を継続します（`-n/--dry-run` 時は clone 計画のみ表示）。
submodule 更新の既定値は `config.yaml` の `repo.sync.submodule_update` で制御し、
CLI では `--submodule` / `--no-submodule` で明示的に上書きできます。
`ui.tui=true` の場合は `--tui` なしでも、更新の進捗・ログ・失敗状態をインタラクティブに表示します。
コマンド単位で上書きしたい場合は `--tui` / `--no-tui` を使用します。

`repo cleanup` はマージ済みローカルブランチの削除を行います（安全側優先）。
`repo.cleanup.target` に `merged` / `squashed` を設定できます。
`merged` は git のマージ判定（`--merged`）に基づき、通常削除（`git branch -d`）します。
`squashed` は GitHub の PR 情報に基づき「PR は merged だが git 的には未マージ」なブランチを強制削除（`git branch -D`）します。
このとき **PR の head commit とローカルブランチ先頭コミットが一致する場合のみ** 削除対象にします（安全側のため）。
削除計画の精度を担保するため、DryRun（`-n/--dry-run`）でも `git fetch --all` は実行します（ただし DryRun 時は `--prune` を無効化します）。

`repo branch-clean` は、複数リポジトリの不要ブランチを次の4カテゴリで検出します。

| カテゴリ | 内容 | 既定の扱い |
| --- | --- | --- |
| `MERGED` | デフォルトブランチにマージ済みのローカルブランチ | 選択候補、自動実行対象 |
| `UNMERGED` | upstream が gone（リモート側で削除済み）のローカルブランチ | 表示のみ（`--force` 指定時のみ強制削除対象） |
| `STALE-REF` | リモートに存在しないリモートトラッキング参照 | 選択候補、自動実行対象 |
| `NO-UPSTREAM` | アップストリーム未設定のローカルブランチ | 表示のみ（`--force` 指定時のみ強制削除対象） |

実行モードは、既定では Survey の MultiSelect で削除対象を選択し、最後に `[y/N]` で確認します。`--dry-run`（`-n`）は候補表示のみ、`--yes`（`-y`）は安全な `MERGED` / `STALE-REF` のみを自動整理します。`--exclude <branch>` は除外ブランチを複数指定でき、`--no-fetch` は事前 fetch を省略します。

### 環境変数 (`env`)
```
dsx env unlock              # Bitwardenをアンロックして BW_SESSION をシェルに設定
dsx env unlock --sync       # アンロック後にBitwardenサーバーと強制同期（トークンロール後など）
dsx env status              # Bitwarden セッション状態を確認
dsx env export              # Bitwardenから環境変数をシェル形式でエクスポート
dsx env run <cmd>           # 環境変数を注入してコマンドを実行（bw sync なし・高速）
dsx env run --sync <cmd>    # Bitwardenと強制同期してからコマンドを実行
dsx env run --detach <cmd>  # 環境変数を注入してGUIアプリをデタッチ起動
dsx env run --sync --detach -- <cmd>  # 同期後にデタッチ起動
```

**`env unlock` の使用方法（親シェルへの BW_SESSION 反映）:**
```powershell
# PowerShell
dsx env unlock | Invoke-Expression

# トークンロール後（強制同期）
dsx env unlock --sync | Invoke-Expression
```
```bash
# bash / zsh
eval "$(dsx env unlock)"
```

**GUIアプリ（Claude Desktop など）のショートカット設定例:**

ショートカットの「ターゲット」に以下を設定することで、Bitwardenから環境変数を注入した状態でGUIアプリを起動できます。
```
pwsh.exe -WindowStyle Hidden -Command "dsx env run --detach -- 'C:\Users\%USERNAME%\AppData\Local\AnthropicClaude\Claude.exe'"
```

`env run` は `bw sync` をデフォルトでスキップします（ローカルキャッシュを使用）。シークレットの更新を即時反映したい場合は `--sync` フラグを指定してください。

`env unlock` は既にアンロック済みの場合、即座に既存の BW_SESSION トークンを返します（`bw unlock` を実行しません）。

### 設定管理 (`config`)
```
dsx config init       # 対話形式のウィザードで設定ファイルを生成
dsx config show       # 現在の設定を表示（YAML）
dsx config validate   # 設定内容を検証
dsx config uninstall  # シェル設定からdsxを削除
```

### 終了コードと機械可読なイベント出力

| 終了コード | 条件 |
|---|---|
| `0` | 失敗がない。警告と、未インストールのマネージャ・pull を実行しなかったリポジトリのスキップは `0` |
| `1` | 更新に失敗したものがある、キャンセルまたはタイムアウトで完了していない、または設定・root などの致命的なエラー |

警告やスキップに気づけるよう、`--events-file <パス>` で、ジョブごとの結果と終了時の要約（更新・失敗・スキップ・警告の件数と理由）を JSON Lines で書き出せます。人が読む出力は変わりません。スキーマ（版つき）は [docs/Events_Schema.md](docs/Events_Schema.md) を参照してください。

### 診断ログ（出力の誤解析を後から調べる）

`dsx sys update` が解析する確認系コマンド（`winget upgrade`・`scoop status`・`apt list --upgradable`・`rustup check`）の**生出力と環境情報**を、ローカルのファイルへ保存できます。「更新があるのに最新と表示された」「件数が合わない」といったときに、実際の出力を後から確認するためのものです。**既定は無効**で、設定ファイル（`~/.config/dsx/config.yaml`）で有効にしたときだけ保存します。

```yaml
diagnostics:
  enabled: true        # 既定: false
  capture: anomaly     # anomaly（既定）: 判定不能の疑い、またはコマンド失敗のときだけ / all: 毎回
  dir: ""              # 保存先（絶対パス）。空なら下記の既定の保存先
  max_files: 20        # 保持するファイル数（超えた分は古いものから削除）
  max_total_mb: 20     # 合計容量の上限（MiB。超えた分は古いものから削除）
```

- **保存先（既定）**: Windows は `%LOCALAPPDATA%\dsx\diagnostics`、Linux/macOS は `$XDG_STATE_HOME/dsx/diagnostics`（未設定なら `~/.local/state/dsx/diagnostics`）。dsx の 1 回の実行につき `diag-<UTC時刻>-<PID>.jsonl` を 1 つ作ります（JSON Lines。先頭の `meta` 行に dsx の版・OS・ロケール・`NO_COLOR` の有無・出力が端末か・`--events-file` の有無、続く `capture` 行にマネージャ・コマンド・終了コード・疑いの理由・ツールの版・出力）。Arbor 経由で起動した場合も同じ設定・同じ保存先です。
- **ローカルだけ**: 外部へは送信しません。ファイルは利用者だけが読める権限（Linux/macOS は 0600、ディレクトリは 0700。Windows は `%LOCALAPPDATA%` の利用者別のアクセス権）で作ります。
- **伏せ字化**: 保存前に、ホームのパス（`~`）・ユーザー名（`<user>`）・ホスト名（`<host>`）・トークンや認証情報らしい文字列を置き換えます。**完全ではありません**（未知の形式は残り得ます）。Issue などに貼るときは、**必ず内容を確認してから**にしてください。
- **対象外**: 更新を実行するコマンド（`upgrade --all` など）の出力は保存しません。1 回の出力は 256 KiB までで、超えた分は切り捨てます。
- 保存に失敗しても更新は止めず、警告を 1 回だけ表示します。

## 📋 リリース方針（v0.9.0）

本バージョンは **Windows の配布経路を MSIX に統一**し、MSIX の自動更新とワンライナー導入を提供するリリースです。

### 主な変更

- Windows では署名済み MSIX と `.appinstaller` による導入・自動更新に対応
- PowerShell ワンライナーで署名証明書の信頼登録と MSIX 導入を実行可能
- Windows の `go install` による dsx の導入・更新を廃止（Linux / macOS は従来通り）

### 推奨運用（当面）

- Windows では [Windows でのインストール（MSIX）](#windows-でのインストールmsix) のワンライナーを使用する
- `go install` 版から移行する場合は、MSIX 版を導入した後に `~/go/bin/dsx.exe` を削除し、`dsx config init` を再実行する
- Linux / macOS では従来通り `dsx self-update` を使用する

### 既知の制約

- Windows の MSIX 自動更新は `.appinstaller` の更新確認に依存する
- Windows の MSIX 版では `dsx self-update` は更新方法を案内するのみで、`go install` は実行しない

## 🧪 日常運用（マニュアルテスト手順）

日次運用を想定した、実行順の確認手順です。

### 0. 初回のみ: 設定ファイルを生成（必須）

```bash
dsx config init
```

`repo list` / `repo update` は `repo.root` 設定を利用するため、初回は先に `config init` を実行してください。

### 1. 依存関係と設定の確認

```bash
dsx doctor
dsx sys list
dsx repo list
```

### 2. Dry-run で計画確認（本実行前）

```bash
dsx sys update -n --tui
dsx repo update -n --tui
dsx repo branch-clean --dry-run --no-fetch
```

非TTY環境（CIやリダイレクト実行）では、`--tui` / `ui.tui=true` による TUI 指定は通常表示へ自動フォールバックします。

### 3. `run` の確認

```bash
dsx run -n
```

`dsx run` は `sys update` と `repo update` を順次実行します。Bitwarden のアンロックと環境変数の読み込みは行いません（未解錠でも、`bw` が無くても動きます）。
シークレット（環境変数）が必要なときだけ、`dsx env` を使います。`dsx run` に環境変数を渡すなら `dsx env run -- dsx run` です。
`--dry-run` / `--tui` / `--no-tui` / `--jobs` / `--log-file` フラグは `sys update` / `repo update` に伝播されます。
システム更新が失敗してもリポジトリ同期は続行し、全フェーズ完了後にエラーをまとめて報告します。

### 4. 本実行（通常運用）

```bash
dsx sys update --tui -j 4
dsx repo update --tui -j 4
```

### 5. 結果確認

- 失敗件数が 0 か
- スキップ理由が想定どおりか（キャンセル/タイムアウトなど）
- 必要に応じて `--verbose` で詳細ログを再確認

### 6. `setup-repo` との比較（移行期間の手動チェック）

`repo` 系は安全側優先のため、状態によっては `dsx repo update` がスキップすることがあります。
移行期間中は `setup-repo` でも同期を実行し、結果の差分がないことを確認してください。

- 実行順（例）:
  - `dsx repo update --tui -j 4`
  - `setup-repo sync`
- 確認観点:
  - スキップが出た場合、理由に応じた復旧ができること（例: デフォルトブランチへ戻す / stash を解消する / `git remote set-head <remote> -a` を実行する）
  - `dsx repo list` のステータスが想定どおりであること
  - `git status` が想定どおりであること
  - サブモジュールを利用している場合、`git submodule status` が想定どおりであること

## 🧯 トラブル時の復旧手順

問題が出た場合は、まず次の順で復旧してください。

1. 設定再生成: `dsx config init`
2. 設定確認: `dsx doctor`
3. `repo.root` 見直し: `~/.config/dsx/config.yaml` の `repo.root` が実在し、運用対象と一致しているか確認
4. Dry-run 再確認:
   - `dsx sys update -n --tui`
   - `dsx repo update -n --tui`
5. 必要に応じて `setup-repo` で整合を取り、再度 `dsx repo update` を実行
6. GitHub のレート制限（`429 Too Many Requests` / `secondary rate limit`）が出る場合:
   - 数十秒〜数分待ってから再実行
   - `repo cleanup` で頻発する場合は並列数を下げる（例: `dsx repo cleanup -j 1`）
   - どうしても復旧できない場合は `repo.cleanup.target` から `squashed` を外し、`merged` のみで運用（GitHub API 呼び出しを抑制）

## 🔑 環境変数の使用

### 方法1: シェルに環境変数を読み込む（eval）

Bitwardenから環境変数を現在のシェルに読み込むには：

```bash
# Bitwardenから環境変数をエクスポート
eval "$(dsx env export)"

# 確認
echo $GPAT
```

**PowerShell:**
```powershell
& dsx env export | Invoke-Expression
```

`BW_SESSION` が未設定またはロック済みの場合、`dsx env export` / `dsx env run` は必要に応じて Bitwarden を再アンロックします。
`dsx env export` を評価すると、新しい `BW_SESSION` も現在のシェルに反映されます。
手動で先にアンロックする場合は、PowerShell では `dsx env unlock | Invoke-Expression` を使用してください。
`dsx env unlock ; dsx env export` のように `;` で並べても、`unlock` の出力は親シェルに反映されません。
`dsx env export` の出力にはシークレットと `BW_SESSION` が含まれるため、ファイル保存用途には使用しないでください。
非対話環境では自動アンロックを行わないため、事前に `BW_SESSION` を設定してください。

PowerShell 用の `dsx-env` シェル連携を利用している環境で `Cannot convert 'System.Object[]' to the type 'System.String'` が出る場合は、
旧版のシェル連携スクリプトが残っている可能性があるため、`dsx config init` を再実行して `init.ps1` を再生成してください。

### 方法2: サブプロセスに環境変数を注入する（推奨）

`eval` を使わずに安全にコマンドを実行できます：

```bash
# 環境変数を注入してコマンドを実行
dsx env run npm run build
dsx env run go test ./...
```

同じシェルセッション内で `dsx env run` を繰り返し使う場合は、先に `dsx env unlock | Invoke-Expression`（PowerShell）または `eval "$(dsx env unlock)"`（bash/zsh）を実行しておくと、毎回のマスターパスワード入力を避けられます。

この方法は以下の利点があります：
- `eval` のリスクを回避
- コマンドの終了コードを保持
- 親シェルに影響を与えない

**注意**: `dsx run` は環境変数を読み込みません（Bitwarden に触れません）。環境変数を渡して実行するなら `dsx env run -- dsx run`、親シェルに反映するなら `eval "$(dsx env export)"` または `dsx-env` 関数（シェル統合）を使用してください。

## 🛠 開発

### 前提条件

開発には [Task](https://taskfile.dev/) (go-task) を使用します。

**インストール:**
```bash
# Go
go install github.com/go-task/task/v3/cmd/task@latest

# Homebrew (macOS/Linux)
brew install go-task

# Scoop (Windows)
scoop install task

# Chocolatey (Windows)
choco install go-task
```

### 開発コマンド

```bash
task --list      # 利用可能なタスク一覧

# 日常運用（まずこれ）
task check       # 標準品質チェック（fmt → vet → test → lint）
task daily       # task check のエイリアス

# その他よく使うコマンド
task build       # バイナリをビルド（dist/に出力）
task test        # テスト実行
task lint        # リンター実行
task fmt         # コードフォーマット
task dev         # 開発サイクル（fmt → test → build）
task pre-commit  # コミット前チェック
task secrets:install # gitleaks をインストール（初回のみ）
task secrets     # gitleaks でシークレット混入をチェック
task clean       # ビルド成果物を削除
task tidy        # go mod tidy

# リリース検証
go install github.com/goreleaser/goreleaser/v2@latest
task release:check  # GoReleaser 設定の検証
task snapshot       # スナップショットビルド（ローカル検証用）
```

`task release:check` / `task snapshot` は `goreleaser` コマンドが必要です。未導入の場合は上記の `go install` で事前に追加してください。

依存更新には [共有 Renovate 設定](https://github.com/scottlz0310/renovate-config) を使用します。`renovate.json` は共有プリセットの継承を基本とし、リポジトリ固有のルールだけを追加します。

### リリース手順

リリースは [release-automate](https://github.com/scottlz0310/release-automate) で自動化しています。タグの手動作成・push はしません。

1. `CHANGELOG.md` の `[Unreleased]` に変更内容を書いておく（この内容がそのまま Release ノートになります）。
2. Actions の **Prepare Release** を起動し、`target_version`（例: `0.11.0`）を入力する。Bot が `chore(release): vX.Y.Z` の PR を作ります。
3. PR を確認して **Squash and merge** する。
4. **Release** workflow が、タグと draft Release を作り、GoReleaser のビルド・署名済み MSIX・checksum を添付し、Release から再取得して検証したうえで公開します。

失敗したときは、新しいタグを切らず、同じ実行で「Re-run failed jobs」を使います。

### Windows で `task lint` が gofmt で落ちる場合

Windows で Git の `core.autocrlf=true` を使っていると、`.go` ファイルが CRLF でチェックアウトされることがあり、
`task lint`（gofmt チェック）が差分扱いになって失敗します。

このリポジトリは `.gitattributes` で Go 関連ファイルを LF に固定していますが、**既存のクローン**は一度再チェックアウトが必要な場合があります。

作業ツリーがクリーンな状態で、以下を実行してください：

```powershell
git status --porcelain
git checkout -f -- .
task lint
```

### 品質基準

- **カバレッジ閾値**: 30%（段階的に引き上げ予定）
- **リンター**: golangci-lint（`.golangci.yml` で設定）
- **静的解析**: go vet

## 📅 ステータス

現在 **v0.10.2（安定版）** です。
詳細なロードマップについては [docs/Implementation_Plan.md](docs/Implementation_Plan.md) を参照してください。

## 📄 ライセンス

[LICENSE](LICENSE) を参照してください。
