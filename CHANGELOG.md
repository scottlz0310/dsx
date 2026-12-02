# Changelog

このプロジェクトのすべての重要な変更はこのファイルに記録されます。

フォーマットは [Keep a Changelog](https://keepachangelog.com/ja/1.0.0/) に基づいています。

## [Unreleased]

### Added

- **Go updater のメジャーバージョンアップ（SIV `/v2`, `/v3` 等）への自動追従に対応**: `sys.managers.go.targets` の `@latest` 対象について、インストール済みバイナリのモジュール情報をもとに後継メジャーバージョン（`/v2`, `/v3`, ...）の安定版を自動探索し、`sys update` 実行時に最新メジャーのパッケージパスへ解決して更新するようにした（プレリリース版・固定バージョン指定は対象外）。既定で有効で、`sys.managers.go.allow_major: false` により抑止できる（`dsx config validate` でも `sys.managers.go` の `targets` / `allow_major` の型チェックと未知キー警告を検証）。バイナリ照合はメジャーバージョンを除いた正規化パスへフォールバックし、既に新メジャーを導入済みのバイナリを旧メジャーへダウングレードしない。あわせて `dsx sys discover --apply` では、既存 `@latest` エントリと同じツールの新メジャーバイナリを検出した際に重複追加せず新パスへ置換する（固定バージョン指定は保護）。また末尾が `/v2` 等のツール名抽出を改善した。

## [0.17.0] - 2026-11-25

### Added

- **Cargo updater の Git パッケージ更新（`-g`）と `--locked` オプションに対応（#197）**: `sys.managers.cargo` に `git`（既定 `true`）と `locked`（既定 `false`、`cargo-update` v14.1.0 以上が必要）を追加し、`cargo-install-update`（v19-/v20+ 両形式）の実行引数へ反映するようにした。Git リポジトリ由来のツール（`cargo install --git ...`）も設定なしで一括更新でき、`--tag` 導入品の追従を避けたい場合は `git: false` で無効化できる。`locked: true` で v14.1.0 未満が検出された場合は更新前に `cargo install cargo-update` によるアップグレードを案内する。`DryRun`（`dsx sys update -n`）では従来のインストール済み一覧表示を維持しつつ、有効なオプションをメッセージに併記する。また `dsx config validate` で `sys.managers.cargo` の型不正エラーと未知キー警告を検証し、Windows で更新失敗時は `$CARGO_HOME/bin` 配下の実行中プロセスを検出した場合にエラーへ補足メッセージを付与する。

### Changed

- `renovate.json` の `extends` から、中央プリセットで解除済みの非推奨プリセット（`options/schedule`・`options/security`）への参照を削除した。スケジュール・待機期間・自動マージ等は中央側で既に解除されているため更新の挙動は変わらず、Dependency Dashboard の警告表示が消える。

### Fixed

- **Cargo updater の混在更新件数集計・部分成功の引き継ぎとマネージャ設定適用失敗時の終了コードを修正（#197）**: `cargo install-update` が crates.io と Git パッケージのグループ別集計行の後に `Overall updated` 行を出力する際、先頭の `Updated` 行で途中終了して件数を誤集計する不具合を修正した（`Overall updated` を最優先し、未出力の v19- のみグループ行を合算）。また部分成功を伴う非ゼロ終了時にも成功件数を集計し、`dsx sys update` のサマリーと `--events-file` へ引き継ぐようにした。あわせて `dsx sys update` でマネージャ設定の適用に失敗した際、警告のみで終了コード 0 になっていた挙動を改め、エラー終了（終了コード 1）するようにした。
- **dry-run（-v）で更新の有無を判定できない cargo / uv tool / pipx が、更新先の版が空欄の「更新パッケージ」として表示されていた（#184）**: これら 3 マネージャの Update(DryRun: true) は更新可否を事前判定せずインストール済み一覧をそのまま UpdateResult.Packages へ入れており、CLI 側も常に見出しを 更新パッケージ:、行形式を 名前: 現在版 → 新版 として出力していた。UpdateResult.InstalledPackages に一覧を分離し、CLI の詳細表示では インストール済み（更新の有無は実行時に判定）: の見出しで → を付けず現在版のみ表示するようにした。あわせて 更新パッケージ: 側も新旧バージョンの有無に応じて整形し、新版が空のときに →  や不要な末尾空白を出さないようにした。

## [0.16.0] - 2026-11-02

### Added

- **診断ログ（解析対象コマンドの生出力と環境情報のローカル保存。#175）**: `sys update` が解析する確認系コマンド（`winget upgrade`・`scoop status`・`apt list --upgradable`・`rustup check`）の出力を、後から原因を追えるように、ローカルのファイルへ保存できるようにした。**既定は無効**で、設定の `diagnostics` で有効にしたときだけ動く（`enabled` / `capture`: `anomaly`（判定不能の疑いまたはコマンド失敗のときだけ。既定）か `all`（毎回）/ `dir` / `max_files`（既定 20）/ `max_total_mb`（既定 20））。dsx の 1 回の実行につき JSON Lines を 1 ファイル（先頭に dsx の版・OS・ロケール・`NO_COLOR` の有無・出力が端末か・`--events-file` の有無、続く各行にマネージャ・コマンド・終了コード・疑いの理由・ツールの版・出力）を作り、件数と合計容量の上限を超えた分は古いものから削除する。保存先は Windows が `%LOCALAPPDATA%\dsx\diagnostics`、Linux/macOS が `$XDG_STATE_HOME/dsx/diagnostics`（未設定なら `~/.local/state/dsx/diagnostics`）で、利用者だけが読める権限で作り、外部へは送信しない。保存前に、ホームのパス・ユーザー名・ホスト名・トークンらしい文字列を伏せ字にする（完全ではないため、共有前に内容の確認が必要）。更新を実行するコマンドの出力は対象外。保存に失敗しても更新は止めず、警告を 1 回だけ表示する。Arbor 経由の起動でも同じ設定・保存先を使う。

### Fixed

- **uv tool / pipx の「更新成功」の件数が、インストール済みの件数になっていた（#183）**: 両者の `Update` が、更新の有無にかかわらず、インストール済みのツール数を `UpdatedCount` にしていた。更新が無くても「N 件のツールを確認・更新しました」と表示され、更新サマリーの「更新成功」と、Arbor が読む実行イベントの `Updated` が水増しされた（例: uv tool に `pre-commit` 1 件だけがあり更新が無い状態で、他の 3 件の更新と合わせて「更新成功: 4 件」と出る）。更新の前後で `uv tool list` / `pipx list --json` のバージョンを比べ、**版が変わったものだけ**を更新として数え、`更新前 → 更新後` を表示するようにした。更新が無ければ「更新なし」。新しく増えたツールや、一覧から消えたツールは数えない。更新後の一覧を取得・解釈できなかったときは、件数を作らず、判定不能の疑い（`parse_suspect`）として警告する（更新自体は実行済みのため、失敗には変えない）。cargo は `cargo install-update` の出力から件数を数えており、fwupdmgr は更新待ちの件数を数えているため、対象外

## [0.15.0] - 2026-11-02

### Added

- **マネージャ出力の「判定不能の疑い」を警告する（#174）**: scoop の更新ゼロ誤判定（v0.14.1 で修正）のように、更新の兆候があるのに「最新です」と成功扱いになる見落としに気づけるようにした。winget・scoop・apt・rustup で、表の出力があるのに更新可能が 0 件、解析結果の文字列が崩れている（不正な UTF-8）、旧バージョンが全件で空、`update available` の行を解釈できない、といった矛盾を検知すると、`sys update` が CLI に `判定不能の疑い:` の警告行を出し、`--events-file` に `warning` イベント（`category: parse_suspect`、`subject` はマネージャ名）を記録して `summary.warning_items` にも載せる。検知のみで、更新の実行・件数・ジョブの結果（success）・終了コードは変えない。イベントの schema の版は上げない（`docs/Events_Schema.md` に `parse_suspect` を追記）。

### Fixed

- **winget の更新可能件数が日本語環境で水増しされていた（#174）**: 列位置をバイト位置で算出していたため、全角文字を含む日本語ロケールの表でずれていた。また、`upgrade --all` では更新されない「明示的対象化が必要」な 2 つ目の表の行や、表の後ろの案内文も更新可能として数えていた。実機（ja-JP）では更新可能 2 件なのに 6 件（壊れた文字列を含む）と数え、「6 件を更新しました」「更新成功: 8 件」のように件数が多く表示されていた。列位置をヘッダー行から表示幅（全角=2）で算出し、先頭の表だけを数えるようにした。更新そのものは従来から正しく実行されている。

- **apt が日本語ロケールで旧バージョンを取得できなかった（#174）**: `apt list --upgradable` はロケールで出力が翻訳され、日本語では `[… からアップグレード可]` となって `upgradable from:` が消えるため、更新可能パッケージの旧バージョンが空になっていた（件数は一致）。解析対象の `apt list` を `LANG=C` / `LC_ALL=C` で実行するようにした。親シェルや Arbor の環境は変更せず、子プロセスにだけ渡す。

- **nvm が毎回「Node.js が 1 件更新可能」と誤判定していた（#174）**: 最新バージョンの一覧に先行リリース（`v27.0.0-alpha.0.0.0` など）が含まれると、安定版 27.0.0 として扱っていた。実際には導入済みで `nvm install` が何も変更しないため、毎回「更新可能」と表示され、サマリーの件数も水増しされていた（先行リリースが実際にインストールされる可能性もあった）。先行リリース（`-alpha`・`-rc` など）を安定版として扱わないようにした。あわせて、`nvm list` で最新の安定版が導入済みと分かる場合は、既定（アクティブ）の版が古くても更新対象にしないようにした（`nvm install` は導入済みの版を再導入せず、既定の版も切り替えないため）。

### Changed

- 解析対象コマンドの `LANG=C` / `LC_ALL=C` 固定を、updater ごとの個別記述から共通関数（`localeCEnv`）に集約した（挙動の変更なし）。

## [0.14.1] - 2026-11-02

### Fixed

- **Scoop のパッケージ更新が実行されず「最新です」と誤判定されていた**: scoop シムが pwsh を優先して起動する環境では、`scoop status` の表ヘッダー・区切り行に ANSI エスケープシーケンスが含まれ、区切り行を検出できず更新可能数が常に 0 になっていた。パース前にエスケープシーケンスを除去するようにした。

## [0.14.0] - 2026-11-01

### Added

- **グローバルツールの復元実行（#91 Phase 3）**: `dsx sys restore --file dsx-tools.yaml` から `--dry-run` を外すと、復元計画の「追加候補」だけをインストールする。既存ツールの削除・ダウングレードは行わず、解決不能な項目があるときは何も実行しない。個別の失敗は続行したうえでマネージャ・パッケージ付きで集約報告し、終了コード1で終了する。 winget は標準入力が空のため、対話を発生させない `--disable-interactivity` と同意フラグ付きで実行する。

- **グローバルツールの復元計画（#91 Phase 2）**: `dsx sys restore --file dsx-tools.yaml --dry-run` を追加。manifest の厳密な検証、初期8マネージャの現状との比較、提供版・source・対応可能な OS / CPU 条件の照会、予定コマンドと解決不能項目の表示に対応する。既存構成の変更やインストールは行わず、解決不能・取得失敗は終了コード1で報告する。pnpm のグローバル一覧・提供版照会ではプロジェクトの pin による本体自動導入を抑止する。

- **グローバルツール構成の保存（#91 Phase 1）**: `dsx sys snapshot --output dsx-tools.yaml` を追加。Go / npm / pnpm / pipx / uv / Cargo / RubyGems / winget のインストール済み一覧を、バージョン付きの共通 YAML に安定ソートして保存する。`sys.enable` に依存せず検出し、取得失敗時は保存しない。既存ファイルの上書きには `--force` が必要。認証情報・ローカルパス・取得元 URL は保存せず、生成後に手動編集して管理できる。復元コマンドは後続で実装する。

## [0.13.2] - 2026-10-23

### Fixed

- **MSIX 版のインストールワンライナー実行時に BOM による構文エラーと証明書ストア解決失敗が起きていた**:
  - `scripts/install.ps1` を `[Text.Encoding]::UTF8.GetString(...)` 経由で取得して `iex` に渡す際、スクリプトの UTF-8 BOM が先頭に残り `?#Requires` や `param` の構文エラーになっていた問題を、`InstallCommand` に `.TrimStart([char]0xFEFF)` を追加して解消した。
  - Windows PowerShell 5.1 環境下で `Microsoft.PowerShell.Security` の読み込み失敗等により `Cert:\` プロバイダが解決できない場合でも、.NET 標準の `System.Security.Cryptography.X509Certificates.X509Store` を用いることで証明書の確認およびインポートが確実に完了するようにした。

## [0.13.1] - 2026-10-21

### Fixed

- **Bun のグローバルパッケージが 1 つも無いとき、`bun` が失敗になっていた**: グローバルの `package.json` / lockfile は初回の `bun add -g` まで作られず、無い状態の `bun outdated -g` は `error: missing package.json, nothing outdated`（または `missing lockfile, nothing outdated`）で終了コード 1 になる。dsx はこれを更新の失敗として報告し、`dsx sys update` / `dsx run` が毎回「失敗あり」（終了コード 1）になっていた（bun 1.4.3、Ubuntu で確認）。「Bun のグローバルパッケージがありません」として成功扱い（更新 0 件）にする。それ以外の `bun outdated -g` の失敗（ネットワーク、ロックファイルの移行失敗など）は、従来どおり失敗にする。
- **`dsx sys update` と `dsx run` が `control.timeout` を読んでいなかった**: 全体のタイムアウトは `--timeout`（既定 10m）だけで決まり、`config.yaml` の `control.timeout` は `repo` の各コマンドにしか効かなかった。winget のように時間のかかるマネージャがある環境で、設定を伸ばしても `sys` / `run` が 10m で打ち切られていた。`--timeout` を明示したときはそれを、無ければ `control.timeout` を、どちらも解釈できなければ 10m を使う。
- **Windows で `uv` / `uvx` が実行中のとき、`uv self update` が失敗していた**: Windows は実行中の exe を置き換えられないため、`uvx windows-mcp serve` のように他のツールが `uvx` を常駐させていると、`uv self update` が exit 2 で失敗し、Daily Refresh が毎回「失敗あり」になっていた。更新の前に、更新で置き換える `uv` と同じディレクトリの `uv.exe` / `uvx.exe` / `uvw.exe` が実行中かを確認し、実行中なら更新を見送る。表示は「実行中のため見送り（現在 → 更新可能、実行中のプロセス）」で、終了コードは 0。通常更新フェーズは継続する。実行中かを確認できないときは、更新せずにエラーにする。TUI の進捗画面は見送りを成功と同じ表示にするため、画面を閉じた後に見送りの理由を出力する。Unix 系は実行中でも置き換えられるため、確認しない。

### Added

- イベント出力に、`skipped` の理由コード `in_use`（更新対象が実行中で見送った）を追加した。終了コードには影響しない。スキーマの版は上げない（`code` の値の追加）。[docs/Events_Schema.md](docs/Events_Schema.md) に記載。

### Changed

- **`tasks.md` を廃止**: 未完了作業の管理を、repo 外のハンドオフに一本化し、`tasks.md` を削除した。完了済みの履歴は git の履歴（`git log -- tasks.md`）と `docs/archive/tasks_v0.2.3.md` に残る。`AGENTS.md`・`CONTRIBUTING.md`・`.github/copilot-instructions.md` の参照を直した。

## [0.13.0] - 2026-10-20

### Added

- **機械可読なイベント出力（`--events-file`）と終了時の要約（#152）**: `dsx run` / `dsx sys update` / `dsx repo update` に `--events-file <パス>` を追加した。マネージャ・リポジトリごとの開始と結果、警告、終了時の要約（更新・失敗・スキップ・警告の件数と理由）を、スキーマ版つきの JSON Lines でファイルに書き出す。未インストールのマネージャのスキップのような、ログを読まないと気づけないことを、テキストの解析なしに取得できる（Arbor の受け入れ側は arbor#341）。人が読む標準出力・標準エラーは変えない。`dsx run` では sys と repo が 1 つのファイルを共有する。スキーマと終了コードの意味は [docs/Events_Schema.md](docs/Events_Schema.md) と README に記載した。
- `updater.EnableWarning`: `GetEnabled` の警告を、利用不可と未知のマネージャ名に分けて取り出せる型にした（メッセージは変えない）。

### Changed

- 終了コードの意味を文書化した（README）。挙動は変えない: 失敗・キャンセル・致命的なエラーは `1`、警告と、未インストールのマネージャや pull を実行しなかったリポジトリのスキップだけなら `0`。

- **`internal/secret` の未使用のヘルパーの削除**: どこからも呼ばれていなかった `GetShellName`（シェル判定のデバッグ用）と `GetShellExecutable`、およびそれだけを検査していたテストを削除した。`dsx env export` のシェル判定（`DetectShell`）は変えない。挙動の変更はない。
- **`internal/secret` の整理（#148）**: `dsx run` から Bitwarden を外した（#144）ことで呼び出し元がなくなった `Unlock` と `LoadEnv`（および `LoadStats`・`checkBitwardenPrerequisites`・`fetchBitwardenEnvItems`・`processEnvItems`・`processEnvItem`・`getEnvValue`・`printLoadStats`）と、それだけを検査していたテストを削除した。`dsx env` の挙動は変えない（`Sync`・`UnlockGetToken`・`EnsureBitwardenSession`・`GetEnvVars` は残す）。
- テスト: `getEnvValue` のテストの観点（`value` フィールド優先・`login.password` へのフォールバックと trim・空の値の除外）を、`dsx env` が実際に使う `buildEnvMapFromItems` のテスト（`TestBuildEnvMapFromItems`）へ移した。

## [0.12.0] - 2026-10-19

### Changed

- **破壊的変更**: `dsx run` から、Bitwarden のアンロック・`bw sync`・環境変数の読み込みを外した。処理順序は、システム更新 → リポジトリ同期の 2 つになる。日常の更新にシークレットは要らないため（`secrets.enabled=true` で未解錠でも、`bw` が PATH に無くても動く）。環境変数を `sys` / `repo` の子プロセスに渡したいときは、`dsx env run -- dsx run` で明示的に行う（#144）
- シェル関数 `dsx-sys` / `dsx-repo` / `dsx-run` が、先に `dsx-env`（アンロックと環境変数の注入）を呼ばなくなった。`dsx-env` / `dsx-unlock` は、シークレットが要るときの入口として、そのまま残る。`dsx config init` で `init.*` を再生成すると反映される。`dsx-env` が設定していた `DSX_ENV_LOADED` は、`run` が読まなくなったため、設定しない（#144）
- `dsx doctor`: `secrets.enabled=true` で `BW_SESSION` が未設定のとき、失敗（終了コード 1）にせず、情報として表示する。`bw` コマンドの有無の確認は、これまでどおり（#144）

## [0.11.0] - 2026-10-18

### Added

- `dsx run` に `--root` を追加。指定時は設定ファイルの `repo.root` を上書きして `repo update` にのみ伝播する。未指定時の挙動は従来どおり（#137）

### Changed

- リリースを release-automate（`scottlz0310/release-automate` v2.1.0）に移行。Actions の Prepare Release で `chore(release): vX.Y.Z` の PR を作り、squash マージすると、draft Release の作成、GoReleaser のビルドと署名済み MSIX の添付、Release から再取得した成果物の検証、公開までを自動で行う。Release ノートは本ファイルの該当節を使う。タグの手動 push は不要になった

## [v0.10.2] - 2026-10-09

### Security

- 間接依存の `golang.org/x/text` を `v0.39.0` から `v0.41.0` に更新し、`secure/precis` の細工された入力による panic（GO-2026-6629 / CVE-2026-56851）の修正版を取り込む (#132)

### Changed

- Go のビルドバージョンを `1.27.1` から `1.27.2` に更新 (#129)
- CI ワークフローの `golangci-lint` を `v2.14.0` に更新し、Go 1.27.2 の package export data version 5 に対応。pre-push フックは `task lint` に委譲し、ローカルの gitleaks も CI と同じ `v8.30.1` に更新
- GitHub Actions 内の Go CLI ツール更新ルールを共有 Renovate プリセットに集約し、`renovate.json` のローカル `customManagers` を削除 (#131)

## [v0.10.1] - 2026-10-01

### Fixed

- NVM for Windows v2 Shim mode では `pnpm self-update` がプロジェクトの `packageManager` pin だけを更新するため、選択中 Node.js のグローバル pnpm を更新して `nvm reshim` し、更新後の版を検証するよう修正（#122）

## [v0.10.0] - 2026-10-01

### Added

- `dsx sys update` に pnpm 本体の自己更新を追加。`pnpm self-update` の前に prerelease を含む SemVer 順序で CLI バージョンと registry 上の最新版を読み取り専用で比較し、DryRun では更新を実行しない。pnpm 設定と `COREPACK_ENABLE_PROJECT_SPEC=0` でプロジェクトの `packageManager` pin を避け、呼び出し元の作業ディレクトリを維持して NVM for Windows Shim の Node.js 選択に対応する（#119）

### Fixed

- PowerShell の UTF-8 BOM 付き `install.ps1` を `iex` で実行する際、BOM を明示的に除去するワンライナーへ更新し、`#Requires` と `param` の誤解釈を防止

## [v0.9.0] - 2026-09-10

### Added

- Windows 向け MSIX パッケージ配布を追加。リリース時に署名済み `dsx_x64.msix`・`dsx.appinstaller`・公開証明書 `dsx.cer` を GitHub Release に発行し、`AppExecutionAlias` により PATH から `dsx` を実行できる。子プロセス（go / npm / winget 等）の書き込みが仮想化されないよう、ファイル・レジストリ書き込み仮想化を無効化している（#104）
- MSIX 署名用自己署名証明書の生成スクリプト `packaging/msix/New-SigningCertificate.ps1` と、CI での未署名 MSIX パッケージ化検証を追加（#104）
- PowerShell ワンライナー用の `scripts/install.ps1` を追加。署名証明書の信頼登録と `.appinstaller` 経由の MSIX 導入を自動化し、証明書のインポートだけを必要に応じて管理者権限で実行する（#104）

### Changed

- **BREAKING**: Windows では `go install` による dsx の導入・更新をサポートしないように変更。`dsx self-update` は MSIX 版では `.appinstaller` による自動更新を案内し、MSIX 版以外では MSIX 版への移行手順を示してエラー終了する（Windows 以外は従来通り `go install`）。移行手順: MSIX 版を導入 → `~/go/bin/dsx.exe` を削除 → `dsx config init` を再実行（#111）
- `dsx config init` を MSIX 版で実行した場合、バージョンに依存しない実行エイリアス（`%LOCALAPPDATA%\Microsoft\WindowsApps\dsx.exe`）をシェル連携スクリプトに埋め込むように変更（#111）

## [v0.8.1] - 2026-07-25

### Fixed

- `pnpm` のグローバル更新実行時 (`pnpm update -g --latest`) に `--no-interactive` フラグと `CI=true` 環境変数を追加し、無人・自動実行時の対話プロンプトによるタイムアウトを防止（#101）

## [v0.8.0] - 2026-07-16

### Added

- `dsx sys update` に Bun updater を追加。`bun outdated -g` / `bun update -g --latest` によるグローバルパッケージ更新と、Bun 管理のインストールに対する `bun upgrade` に対応し、Homebrew / Scoop 管理下または所有元不明の本体更新は安全にスキップする（#96）

## [v0.7.0] - 2026-05-30

### Added

- `dsx sys update` にマネージャ本体更新フェーズを追加。対応マネージャは通常更新フェーズの前に `CheckSelfUpdate` / `SelfUpdate` を実行し、dry-run では副作用なしで予定を表示するようになった（#81）
- `uv` updater で `uv self update --dry-run` / `uv self update` による uv 本体更新に対応。`uv tool upgrade --all` は従来通り通常更新フェーズで実行し、self update 非対応のインストール経路では本体更新をスキップする（#81）

### Changed

- `pnpm` のグローバル更新を `pnpm update -g` から `pnpm update -g --latest` に変更し、version range に制限されず latest まで更新するようにした（#81）

## [v0.6.4] - 2026-05-28

### Performance

- `dsx sys update` の cargo 更新処理で `cargo install-update -a` の出力をパースして実際に更新されたパッケージ数を `UpdatedCount` に反映。「更新成功: N 件」の集計が正確になった（#74）
- `dsx sys update` の cargo 更新処理で `cargo install --list` の事前実行を省略。非 DryRun 時は `cargo install-update -a` を直接実行するよう変更し、起動時の余分な CLI 呼び出しを削減（#74）
- `cargo install-update -a` 実行時の `cmd.Stdin` 接続を削除。非対話コマンドへの不要な stdin 転送を除去（#74）

### Fixed

- `dsx sys update` の cargo 更新処理で `cargo-update v20+` の API 変更に対応。バイナリの `--version` 出力でバージョンを自動検出し、v20+（サブコマンド形式 `install-update -a`）と v19-（直接引数 `-a`）を呼び分けることで後方互換を維持。出力サマリ形式（`Updated N...` → `Overall updated N...`）の変更にも追従
- `dsx sys update` の cargo 更新処理で `cargo-update` が未インストールの場合に全パッケージを `cargo install --force` で強制再ビルドしていた問題を修正。`cargo-update` がなければ自動インストールし、`cargo install-update -a`（更新必要分のみ再ビルド）を使用するよう変更（#74）

## [v0.6.3] - 2026-05-20

### Fixed

- `runBWUnlockRaw` (Go 側) が `bw unlock --raw` のマルチライン出力（アップデート通知等が stdout に混入する場合）を正しく処理できず、無効な `BW_SESSION` が設定される問題を修正（最後の非空行のみをセッショントークンとして使用するよう変更。PowerShell `dsx-unlock` の PR #70 修正と同様のパターンを Go 側にも適用）
- `getBitwardenStatus` が `bw status` の stdout にアップデート通知が混入した場合に JSON パースに失敗し、有効な `BW_SESSION` があるにもかかわらず「ロック済み」と誤判断して再アンロックを引き起こす問題を修正（`{` 以降の JSON 部分のみを解析）
- `listBitwardenEnvItems` が `bw list items` の stdout にアップデート通知が混入した場合に JSON パースに失敗する問題を修正（`[` 以降の JSON 部分のみを解析）

## [v0.6.2] - 2026-05-19

### Fixed

- `dsx env export` が `EnsureBitwardenSession()` を二重呼び出しし、パスワード入力を2回要求してしまう問題を修正（`getEnvVarsFunc()` が内部で `EnsureBitwardenSession()` を呼び出すため、`runEnvExport` からの直接呼び出しを排除）
- PowerShell `dsx-unlock` が `bw unlock --raw` のマルチライン出力（アップデート通知等）を正しく処理できず `$env:BW_SESSION` に無効な値が設定される問題を修正（最後の非空行のみをセッショントークンとして使用するよう変更）
- `dsx config init` が生成する `init.ps1` の `dsx-unlock` に同上の修正を適用
- インストール済み `~/.config/dsx/init.ps1` を即時修正（再実行不要）

## [v0.6.1] - 2026-05-19

### Fixed

- `dsx env export` / `dsx env run` が、未設定またはロック済みの `BW_SESSION` を検知した場合に Bitwarden を再アンロックして処理を継続するよう修正
- `dsx env export` が再アンロック後の `BW_SESSION` もシェル向け出力に含め、`Invoke-Expression` / `eval` 後の親シェルへ反映されるよう修正
- `dsx env status --quiet` を追加し、`dsx config init` が生成する `dsx-env` / `dsx-unlock` シェル関数の Bitwarden 状態判定を Go 側の JSON パースに集約
- 非対話環境では `dsx env export` / `dsx env run` が対話的な再アンロックを試みず、事前の `BW_SESSION` 設定を促すエラーを返すよう修正

## [v0.6.0] - 2026-05-15

### Added

- `dsx repo branch-clean` サブコマンドを追加（Issue #1）
  - 4カテゴリ（MERGED / UNMERGED / STALE-REF / NO-UPSTREAM）のブランチを検出
  - インタラクティブ（デフォルト）/ `--dry-run` / `--yes` の3モード対応
  - `survey/v2` による MultiSelect UI（MERGED・STALE-REF をデフォルト選択）
  - `--exclude` で除外ブランチを指定可能、`--no-fetch` で事前 fetch をスキップ可能
  - `--force` フラグを追加（指定時のみ UNMERGED/NO-UPSTREAM を `git branch -D` で強制削除）
  - インタラクティブモードで MultiSelect 確定後に `[y/N]` 最終確認プロンプトを表示（PR #66 レビュー対応）
  - 削除エラー時に終了コード非ゼロ（PR #66 レビュー対応）

### Changed

- `branch-clean` の UNMERGED 判定を `git branch --no-merged` ベースから `upstream:track` ベースに変更（upstream が gone のローカルブランチのみが UNMERGED 候補となり、未 push commit を含む通常の作業ブランチは候補に含まれない）（PR #66 レビュー対応）
- `branch-clean` のデフォルト動作を安全側に変更（`git branch -d` を使用し、未マージのコミットがあるブランチは保持として Skipped に記録）（PR #66 レビュー対応）
- `git remote prune --dry-run` の出力解析を LANG/LC_ALL=C に固定してロケール依存を排除（PR #66 レビュー対応）
- `branch-clean` の STALE_REF 削除を `git remote prune <remote>` の一括削除から `git update-ref -d refs/remotes/<remote>/<branch>` の候補単位削除に変更し、ユーザーが選択した STALE_REF だけが削除されるよう挙動を一致させた（PR #66 レビュー対応）
- `repo branch-clean` CLI ハンドラの到達不能だった分岐（`DeleteBranchCandidates` は常に非 nil の result を返すため `cleanErr != nil` の dead code が存在）を整理し、`cleanResult == nil` 防御パスのみを残して直線化した（PR #66 レビュー対応）
- `internal/repo` パッケージ内に共通定数 `defaultRemoteName = "origin"` を導入し、3 箇所に散在していたリテラルを置き換え（goconst 警告解消）
- ルートヘルプと README に `dsx repo branch-clean` の使用方法を追加し、リリース表記を v0.6.0 に更新

## [v0.5.0] - 2026-05-11

### Added

- Go updater で `go version -m` と `go list -m -json <module>@latest` を使った best-effort の installed/latest 比較を追加し、最新版の Go ツールは `go install` をスキップするよう改善

### Changed

- `dsx self-update` の更新判定ロジックを `internal/selfupdate` に分離し、Go updater からも同じ判定基準を再利用できるよう整理

### Fixed

- `go.targets` に `github.com/scottlz0310/dsx/cmd/dsx` が含まれる場合でも Go updater では `dsx` 本体を `go install` しないよう修正。最新版なら非エラースキップし、更新がある場合のみ `dsx self-update` を案内するエラーに変更

## [v0.4.1] - 2026-05-10

### Fixed

- pnpm v11 で `pnpm outdated -g --format json` の stdout に `[WARN]` 診断行が混入し JSON パースが失敗する問題を修正（`parseOutdatedJSON` でブラケットタグ行を除外してから JSON を抽出するよう変更）

### Changed

- Codecov アップロードに `CODECOV_TOKEN` を追加し、ブランチ保護下でのカバレッジ計測を有効化
- `codecov.yml` を追加し、プロジェクト・パッチカバレッジの閾値（各 1% 低下まで許容）と PR コメント表示を設定

## [v0.4.0] - 2026-05-09

### Added

- `dsx sys discover --apply` フラグを追加。検出した Go バイナリを `config.yaml` の `go.targets` へ自動書き込みする機能を実装
- `dsx sys discover --apply --dry-run` フラグを追加。書き込みは行わず変更内容をプレビュー表示する機能を実装
- `config.SaveAtomic()` を追加。既存 config.yaml のタイムスタンプ付きバックアップを作成した上でアトミックに書き込む
- `--dry-run` 単独指定時のエラー処理を追加（`--apply` との組み合わせが必要）
- `--apply` 時、`config.yaml` 未存在の場合は新規作成する

## [v0.3.0] - 2026-05-09

### Added

- `GoBinaryInfo` 構造体を `internal/updater` に追加（`BinaryPath`・`BinaryName`・`PackagePath`・`ModulePath`・`InstalledVersion`・`GoVersion` の 6 フィールド）
- `ParseGoBinaryInfo(binaryPath, output string)` を実装し、`go version -m` 出力の `path` 行と `mod` 行を個別フィールドに分離して解析
- `UpdateTarget()` メソッドをポインタレシーバで実装（nil ガード付き）
- `DiscoverResult` / `SkippedBinary` 型を `internal/updater` に追加
- `DiscoverGoBinariesInDir(ctx, binDir)` を実装（指定ディレクトリ内の Go バイナリをスキャンし、`go version -m` で情報を収集）
- `DiscoverGoBinaries(ctx)` を実装（`GOBIN` → `GOPATH/bin` → `~/go/bin` の順で自動解決してスキャン）
- `dsx sys discover` コマンドを追加（`GOBIN`/`GOPATH/bin`/`~/go/bin` 内の Go バイナリを検出し、モジュール情報と共に一覧表示）
- Go updater の `targets` 未設定時のメッセージを改善し、`dsx sys discover` コマンドへ誘導するヒントを追加

### Changed

- `ParseGoVersionOutput` を廃止。`path` 行と `mod` 行を同一フィールドに混在させるバグを根本解消

## [v0.2.5] - 2026-04-07

### Fixed

- `dsx self-update` が「完了」と表示しながら実際にバージョンが更新されない問題を修正
  - `go install @latest` は Go module proxy のインデックス遅延により旧バージョンをインストールする場合があった
  - GitHub Releases API で取得した明示バージョン（例: `@v0.2.5`）を指定して `go install` するよう変更

## [v0.2.4] - 2026-04-07

### Added

- `dsx repo list` に `Behind` 列を追加し、Ahead/Behind を一覧で確認できるよう改善
- `scripts/branch-chk.ps1` を追加し、`repo.root` 配下のリポジトリで `DIRTY` / `AHEAD` / `BEHIND` / `NO_UPSTREAM` などの異常状態を一括確認できるよう改善
- [docs/Dev_Tools.md](docs/Dev_Tools.md) に開発補助スクリプトの説明を追加

### Changed

- `repo update` / `dsx run` で発生した `pull` スキップ対象を集約し、完了サマリーに一覧表示するよう改善
- TUI モードの `repo update` / `dsx run` 完了後も、`pull` スキップ一覧をテキストで確認できるよう改善
- `repo update` の DryRun / 実行時に Ahead/Behind を 1 回の Git 呼び出しで取得するよう改善

### Fixed

- `repo update` で `refs/remotes/origin/HEAD` が未設定でも、`pull` を不必要にスキップせず継続できるよう修正
- `repo update` で `AutoStash=true` の tracked 変更ありリポジトリが常にスキップされる問題を修正し、`git pull --rebase --autostash` が有効に動作するよう改善
- `repo update` で `pull` 実行後も `Behind` が残る場合に警告を表示し、成功表示だけで見落とさないよう改善

## [v0.2.3] - 2026-03-27

### Added

- `dsx env unlock` サブコマンドを追加
  - `bw unlock --raw` でBitwardenをアンロックし、`BW_SESSION` 設定コマンドを標準出力に出力
  - `eval "$(dsx env unlock)"` / `dsx env unlock | Invoke-Expression` で親シェルへ反映できる（子プロセスの環境変数が消える問題を解決）
  - 既にアンロック済みの場合は即座に既存トークンを返す（高速）
  - `--sync` フラグでアンロック後にBitwardenサーバーと強制同期（トークンロール直後に使用）
- `dsx env run` に `--sync` / `--detach` フラグを追加
  - `--sync`: Bitwardenサーバーと強制同期してからコマンドを実行（トークンロール後の即時反映）
  - `--detach`: プロセスをデタッチ起動（完了を待たない）。GUIアプリ起動用
  - `--detach` + `--sync` の組み合わせ対応
  - ショートカットのターゲットに設定することでGUIアプリ（Claude Desktopなど）へ環境変数を注入可能
- `GetEnvVarsWithSync()` を `internal/secret` に追加（`--sync` フラグから使用）

### Changed

- `dsx env run` / `dsx env export` がデフォルトで `bw sync` をスキップするよう変更（高速化）
  - 変更前: 毎回 `bw sync`（2〜5秒のオーバーヘッド）
  - 変更後: ローカルキャッシュを使用（0.5秒以下）。即時反映が必要な場合は `--sync` を指定

### Fixed

- CI Lint ジョブの失敗を根本修正
  - `TestRemoveDsxBlock_ブロック操作` を `TestRemoveDsxBlock_マーカーなし` / `TestRemoveDsxBlock_マーカーあり` / `TestRemoveDsxBlock_パーミッション保持` の 3 関数に分割し、循環的複雑度を 16 から各 6 以下に削減（`gocyclo` 違反を解消）
  - `removeDsxBlock` 内の `os.WriteFile` 呼び出しに `//nolint:gosec` コメントを付加し、gosec のパストラバーサル警告（false positive）を抑制（`realPath` は `filepath.EvalSymlinks` で解決済みかつ `filepath.Rel` によるホームディレクトリ境界チェック済みのため安全）
- `dsx sys update` で `rustup check` の exit code 100 をエラーとして扱い更新が失敗する問題を修正
  - `rustup check` は更新がある場合に exit code 100 を返す仕様だが、これを異常終了と誤判定していた
  - `runCommandOutputWithLocaleCAllowExitCodes` ヘルパーを追加し、許容する exit code を指定できるよう共通化

## [v0.2.2-alpha] - 2026-02-26

### Changed

- `dsx --version` が `-ldflags` 未注入時でも `debug.ReadBuildInfo().Main.Version` からバージョン表示できるように改善（`go install ...@latest` 導線を改善）
- `self-update` の開発ビルド判定に `(devel)` を追加し、開発ビルドでは更新比較をスキップする挙動を安定化

## [v0.2.1-alpha] - 2026-02-26

### Added

- `dsx self-update` サブコマンドを追加（`--check` で更新確認のみ実行可能）

### Changed

- `dsx run` / `dsx sys update` の終了時に、`dsx` 本体の更新がある場合のみ最後に通知するよう改善
- `task lint` と CI の lint 実行を `go run .../golangci-lint/v2/...@latest` に統一し、Go バージョン不一致による失敗を回避

## [v0.2.0-alpha] - 2026-02-25

### Added

- `sys update` / `repo update` / `repo cleanup` / `dsx run` に `--log-file` フラグを追加（ジョブ実行ログをファイルに保存）
- GoReleaser によるクロスプラットフォームビルドとリリース自動化を追加（Linux/macOS/Windows）
- GitHub Actions リリースワークフロー（`v*` タグプッシュで自動リリース）を追加
- `task snapshot` / `task release:check` タスクを追加（ローカルでのリリースビルド検証）
- gitleaks によるシークレット混入チェックを追加（GitHub Actions / `task secrets`）
- `config.yaml` に `ui.tui` を追加し、`--tui` なしでも進捗TUIを既定で有効化できるように改善
- `sys update` / `repo update` に `--no-tui` を追加（設定より優先してTUIを無効化）
- `config show` / `config validate` を追加（設定の表示と妥当性チェック）
- `repo cleanup` を追加（マージ済みローカルブランチの整理、squashed 判定対応）
- `sys update` の対応マネージャに `flatpak` / `fwupdmgr` を追加
- `sys update` の対応マネージャに `pnpm` / `nvm` を追加
- `sys update` の対応マネージャに `uv` / `rustup` / `gem` を追加
- `sys update` の対応マネージャに `winget` / `scoop` を追加（Windows 環境対応）
- Windows 環境で `config init` 実行時に `winget` / `scoop` を推奨マネージャとして自動検出
- 環境変数読み込み前に `bw sync` を実行し、Bitwarden のキャッシュを最新化する機能を追加
- 全 Updater（apt/brew/cargo/flatpak/fwupdmgr/npm/pipx/scoop/snap/winget）に fake コマンド方式の Check/Update 統合テストを追加
- `sys update` / `repo update` の E2E テストを追加（`--tui` フォールバック、`--no-tui`、矛盾フラグエラー、終了コード検証）
- `sys update` / `repo update` の完了後に失敗ジョブのエラー詳細を表示する機能を追加（TUI/非TUI 両対応）
- `dsx run` に `--dry-run` / `--tui` / `--no-tui` / `--jobs` フラグを追加（sys/repo に伝播）
- テストカバレッジ改善: `internal/tui` ヘルパー関数テスト追加（32.7% → 56.9%）、`internal/secret` の `mergeEnv` テスト追加、`cmd/dsx` の gh_retry 関数群テスト追加

### Changed

- バージョン管理をハードコード (`const appVersion`) からビルド時 ldflags 注入 (`-X main.version`) 方式に変更
- `dsx run` の Bitwarden 重複呼び出しを削減：シェル関数側で既にアンロック済み・環境変数読み込み済みの場合、Go バイナリ側で `bw status` / `bw list items` の再実行をスキップ（`DSX_ENV_LOADED` マーカーにより判定）
- `dsx run` で `secrets.enabled` 設定を参照し、シークレット管理が無効な場合は bw 操作を完全にスキップするよう改善
- `dsx run` で Bitwarden アンロック失敗時に処理を中断せず、シークレット読み込みをスキップしてシステム更新・リポジトリ同期を続行するよう改善
- `dsx run` でシステム更新失敗時もリポジトリ同期を続行し、全フェーズ完了後にエラーをまとめて報告するよう改善
- `DSX_DEBUG=1` 環境変数で bw コマンドの実行時刻・所要時間をタイムスタンプ付きで出力するデバッグログを追加
- `repo update` のリポジトリ安全性チェック（isDirty/hasStash/isDetachedHEAD）を並列実行に変更し、リポジトリあたりの待ち時間を削減
- `repo update` の安全性チェックと upstream 確認を fetch 完了後に並列実行するよう改善
- `README.md` に Alpha の既知の制約、`setup-repo` 併用の推奨運用、復旧手順（`config init` 再実行 / `repo.root` 見直し）を追記
- `README.md` に `setup-repo` との比較手動チェック（移行期間の確認観点）を追記
- `README.md` にアンインストール手順を追記
- `docs/Implementation_Plan.md` を現状の実装進捗に合わせて更新
- `config init` のシステムマネージャ選択肢に `flatpak` / `fwupdmgr` を追加
- `config init` のシステムマネージャ選択肢に `pnpm` / `nvm` を追加
- `config init` のシステムマネージャ選択肢に `uv` / `rustup` / `gem` を追加
- CLI バージョン番号を `v0.1.0-alpha` に設定し、`dsx --version` で確認可能に変更
- PowerShell 連携スクリプトの `dsx-env` 関数で `dsx env export` の複数行出力を正しく連結して `Invoke-Expression` に渡すよう修正（`System.Object[]` 型エラーを解消）
- PowerShell 連携スクリプトの `dsx-run` 関数で `dsx-sys` / `dsx-repo` / `dsx-env` の成否判定を `$LASTEXITCODE` 依存から関数戻り値判定に変更し、失敗時に後続処理へ進まないよう修正
- `repo update` のジョブ表示名を Windows でも `/` 区切りで表示するよう統一
- `repo update` で未コミット変更（tracked/untracked）/stash 残存/detached HEAD を検出した場合、pull/submodule を行わず安全側にスキップして理由を表示するよう改善
- `repo update` でデフォルトブランチ以外を追跡している場合、pull/submodule を行わず安全側にスキップするよう改善
### Fixed

- `dsx env export` 実行時に読み込んだ環境変数の件数が表示されない問題を修正（stderr に統計情報を出力）
- Windows 環境で `go test ./...` が失敗する問題を修正（ホームディレクトリ環境変数のテスト分離、`gh` 実行モックの Windows 互換化など）
- Windows/PowerShell 環境で `config init` が PowerShell プロファイルパスを文字化けして誤ったフォルダを作成する問題を修正（Base64 経由で取得）
- Windows 環境で Git の `core.autocrlf` により Go ファイルが CRLF になり `task lint` の gofmt チェックが失敗する問題を回避（`.gitattributes` で LF 固定）
- Bitwarden CLI に未ログインの状態で `dev-sync` を実行すると、タイムアウトまで待って失敗する問題を修正（未ログインを即検知し、`bw login` を案内して終了）
- GitHub のレート制限（`429 Too Many Requests` / `secondary rate limit`）発生時に `gh` 呼び出しをリトライ/スロットリングし、`repo update` の GitHub 補完はレート制限時にスキップして処理を継続するよう改善
- Linux 環境で TUI 使用時に標準出力メッセージと Bubble Tea の画面制御が混在して表示が崩れる問題を修正（TUI 起動前の stdout 出力を抑制）
- `sys update --tui` / `repo update --tui` で TUI 完了後にテキストサマリー・完了メッセージが二重表示される問題を修正
- `sys update --tui` で DryRun 通知・sudo 認証メッセージ・TUI 有効通知が TUI 前に出力されて表示が崩れる問題を修正
- `pnpm` でグローバル manifest 不足時に JSON 解析エラーで失敗する問題を修正（通常更新時は自動初期化して1回再試行、DryRun時は案内のみ）

### Infrastructure

- GitHub Actions CI に Windows ランナーでのテスト実行を追加（`go test ./...`）

## [v0.1.0-alpha] - 2026-02-08

### Added

#### コアコマンド
- `dsx run` - 日次の統合タスク実行（Bitwarden解錠→環境変数読込→更新処理）
- `dsx doctor` - 依存ツール（git, gh, bw）と環境設定の診断機能

#### システム更新機能 (`sys`)
- `dsx sys update` - パッケージマネージャによる一括更新
  - `--dry-run` / `-n` フラグでドライラン対応
  - `--verbose` / `-v` フラグで詳細ログ出力
  - `--jobs` / `-j` フラグで並列実行数の指定に対応
  - `--timeout` / `-t` フラグでタイムアウト設定
  - `--tui` フラグで Bubble Tea による進捗表示（マルチ進捗バー・リアルタイムログ・失敗ハイライト）に対応
  - `apt` を単独実行に分離し、他マネージャは並列実行可能に改善
- `dsx sys list` - 利用可能なパッケージマネージャの一覧表示
- 対応パッケージマネージャ:
  - `apt` (Debian/Ubuntu)
  - `brew` (macOS/Linux Homebrew)
  - `go` (Go ツール)
  - `npm` (Node.js グローバルパッケージ)
  - `pipx` (Python CLI ツール)
  - `cargo` (Rust ツール)
  - `snap` (Snap パッケージ)
- 拡張可能な Updater インターフェースとレジストリパターンの採用

#### リポジトリ管理機能 (`repo`)
- `dsx repo update` - 管理下リポジトリを一括更新
  - `git fetch --all` / `git pull --rebase` を実行
  - `--jobs` / `-j` フラグで並列更新に対応
  - `--dry-run` / `-n` フラグで更新計画の確認に対応
  - `--tui` フラグで Bubble Tea による進捗表示（マルチ進捗バー・リアルタイムログ・失敗ハイライト）に対応
  - `--submodule` / `--no-submodule` フラグで submodule 更新設定を明示上書き可能
  - DryRun 時も upstream 有無を確認し、`pull` 計画表示を実挙動と一致させるよう改善
- `dsx repo list` - 管理下リポジトリの一覧表示
  - `config.yaml` の `repo.root` 配下をスキャン
  - `--root` フラグでスキャンルートを上書き可能
  - ステータス表示（クリーン / ダーティ / 未プッシュ / 追跡なし）
- `internal/repo` パッケージを追加（検出・状態取得ロジック）
  - `.git` 判定を厳格化（ディレクトリまたは `gitdir:` 形式ファイルのみをリポジトリとして検出）
- `internal/tui` パッケージを追加（Bubble Tea ベースの進捗UI）
- `repo.sync.submodule_update` 設定を追加（デフォルト: true）
- `internal/runner` を追加（`errgroup + semaphore` による並列実行・結果集計）

#### 環境変数機能 (`env`)
- `dsx env export` - Bitwardenから環境変数をシェル形式でエクスポート
  - bash/zsh: `eval "$(dsx env export)"`
  - PowerShell: `& dsx env export | Invoke-Expression`
  - 安全なクオート/エスケープ処理
- `dsx env run` - 環境変数を注入してサブプロセスでコマンド実行
  - `eval` を使わない安全な実行方式
  - 終了コードの正確な伝播

#### 設定管理機能 (`config`)
- `dsx config init` - 対話形式（survey）による設定ファイル生成ウィザード
  - リポジトリルートディレクトリ
  - GitHubオーナー名
  - 並列実行数
  - 有効化するパッケージマネージャの選択
  - シェル初期化スクリプトの自動設定
- `dsx config uninstall` - シェル設定からdsxを削除
- YAML形式の設定ファイル (`~/.config/dsx/config.yaml`)
- 環境変数 (`dsx_*`) によるオーバーライド対応

#### Bitwarden連携 (`internal/secret`)
- Bitwarden CLI (`bw`) ラッパーの実装
- セッショントークン管理（Unlock/Lock）
- 環境変数アイテムの取得と解析
- シェル形式でのエクスポートフォーマッター

#### 環境認識 (`internal/env`)
- コンテナ内実行の自動検出 (`IsContainer`)
- OS/環境に応じた推奨パッケージマネージャのリコメンド

### Changed

- 初回運用時の導線を改善
  - `repo list` / `repo update` で `repo.root` が未存在かつ設定未初期化の場合、`dsx config init` を明示的に案内
  - `doctor` で「設定ファイルあり / なし（デフォルト値運用）」を区別して表示
- コマンドエラーの二重表示を解消（`rootCmd` のエラー出力ポリシーを整理）
- `sys list` の「有効」列を `✅/❌` 表示に変更
- `sys update --tui` / `repo update --tui` で対象0件時に「TUI未起動」の理由を明示
- `sys.enable` に未インストールのマネージャが含まれる場合、警告を表示してスキップし、処理を継続するよう改善
- `sys update` で sudo が必要なマネージャ（`apt` / `snap`）を実行する前に、単独フェーズ・並列フェーズごとに `sudo -v` で事前認証するよう改善
- `apt` / `snap` の manager 設定で `use_sudo` と旧キー `sudo` の両方を受け付けるよう改善
- `snap` の可用性判定を強化し、`snapd unavailable` の環境では利用不可として自動スキップするよう改善
- `config init` が生成するシェル連携スクリプトを改善
  - `dsx-load-env` が `dsx env export` の失敗時に正しく終了コードを返すよう修正
  - `dev-sync` 互換関数を `Bitwarden 解錠 → 環境変数を親シェルへ読み込み → dsx run` の順で実行するよう改善
  - 設定された実行パスが無効な場合に `command -v dsx`（PowerShell は `Get-Command`）へフォールバック
- `config init` で指定した `repo.root` が未存在の場合に作成確認を追加（拒否時は保存せず終了）
- `config init` の GitHub オーナー入力で `gh auth` のログインユーザーを自動補完するよう改善（手動入力は上書き可能）
- `config init` 実行時に既存 `config.yaml` があれば現在値を初期値として再編集できるよう改善
- `dsx run` の `sys` / `repo` セクションをプレースホルダーから実処理に置き換え、`sys update` → `repo update` を順次実行するよう改善
- `repo update` で `repo.github.owner` を参照し、`repo.root` 配下で不足しているリポジトリを clone したうえで更新を継続するよう改善（dry-run は計画表示のみ）
- README の初回セットアップ手順に `dsx config init` 必須を明記

### Infrastructure

- Go 1.25 による開発環境
- Cobra CLI フレームワークの採用
- Viper による設定管理
- Taskfile.yml によるタスクランナー（Windows互換）
- `task daily` を追加し、日常運用の標準コマンドを `task check` に統一
- golangci-lint による静的解析
  - 循環的複雑度 (gocyclo)
  - 認知複雑度 (gocognit)
  - 重複コード検出 (dupl)
  - エラーハンドリング (errorlint)
  - その他品質チェック
- `wsl` から `wsl_v5` へ移行（非推奨警告を解消）
- GitHub Actions CI/CD（予定）
- DevContainer 対応

### Documentation

- README.md - プロジェクト概要と使用方法
- README.md に利用者向けインストール手順と日常運用（マニュアルテスト）手順を追記
- Implementation_Plan.md - 設計ドキュメント
- Legacy_Migration_Analysis.md - 旧ツールからの移行分析
- AGENTS.md - AIエージェント運用ガイドライン
- CONTRIBUTING.md - コントリビューションガイド
- SECURITY.md - セキュリティポリシー

---

[Unreleased]: https://github.com/scottlz0310/dsx/compare/v0.17.0...HEAD
[0.17.0]: https://github.com/scottlz0310/dsx/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/scottlz0310/dsx/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/scottlz0310/dsx/compare/v0.14.1...v0.15.0
[0.14.1]: https://github.com/scottlz0310/dsx/compare/v0.14.0...v0.14.1
[0.14.0]: https://github.com/scottlz0310/dsx/compare/v0.13.2...v0.14.0
[0.13.2]: https://github.com/scottlz0310/dsx/compare/v0.13.1...v0.13.2
[0.13.1]: https://github.com/scottlz0310/dsx/compare/v0.13.0...v0.13.1
[0.13.0]: https://github.com/scottlz0310/dsx/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/scottlz0310/dsx/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/scottlz0310/dsx/compare/v0.10.2...v0.11.0
[v0.10.2]: https://github.com/scottlz0310/dsx/compare/v0.10.1...v0.10.2
[v0.10.1]: https://github.com/scottlz0310/dsx/compare/v0.10.0...v0.10.1
[v0.10.0]: https://github.com/scottlz0310/dsx/compare/v0.9.0...v0.10.0
[v0.9.0]: https://github.com/scottlz0310/dsx/compare/v0.8.1...v0.9.0
[v0.8.1]: https://github.com/scottlz0310/dsx/compare/v0.8.0...v0.8.1
[v0.8.0]: https://github.com/scottlz0310/dsx/compare/v0.7.0...v0.8.0
[v0.7.0]: https://github.com/scottlz0310/dsx/compare/v0.6.4...v0.7.0
[v0.6.4]: https://github.com/scottlz0310/dsx/compare/v0.6.3...v0.6.4
[v0.6.3]: https://github.com/scottlz0310/dsx/compare/v0.6.2...v0.6.3
[v0.6.2]: https://github.com/scottlz0310/dsx/compare/v0.6.1...v0.6.2
[v0.6.1]: https://github.com/scottlz0310/dsx/compare/v0.6.0...v0.6.1
[v0.6.0]: https://github.com/scottlz0310/dsx/compare/v0.5.0...v0.6.0
[v0.5.0]: https://github.com/scottlz0310/dsx/compare/v0.4.1...v0.5.0
[v0.4.1]: https://github.com/scottlz0310/dsx/compare/v0.4.0...v0.4.1
[v0.4.0]: https://github.com/scottlz0310/dsx/compare/v0.3.0...v0.4.0
[v0.3.0]: https://github.com/scottlz0310/dsx/compare/v0.2.5...v0.3.0
[v0.2.5]: https://github.com/scottlz0310/dsx/compare/v0.2.4...v0.2.5
[v0.2.4]: https://github.com/scottlz0310/dsx/compare/v0.2.3...v0.2.4
[v0.2.3]: https://github.com/scottlz0310/dsx/compare/v0.2.2-alpha...v0.2.3
[v0.2.2-alpha]: https://github.com/scottlz0310/dsx/compare/v0.2.1-alpha...v0.2.2-alpha
[v0.2.1-alpha]: https://github.com/scottlz0310/dsx/compare/v0.2.0-alpha...v0.2.1-alpha
[v0.2.0-alpha]: https://github.com/scottlz0310/dsx/compare/v0.1.0-alpha...v0.2.0-alpha
[v0.1.0-alpha]: https://github.com/scottlz0310/dsx/releases/tag/v0.1.0-alpha
