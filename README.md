# hidume

<img src="assets/mascot/hidume_x8.png" alt="ヒヅメ" width="128" align="right">

マスコットの「ヒヅメくん」がとなりで手伝ってくれる、git クライアントのデスクトップアプリ。
[Claude Code](https://claude.com/claude-code) と組み合わせて、コミットメッセージや PR の文面を書いたり、
エラーの相談に乗ってもらったりできる。

Go + [Wails v2](https://wails.io/) 製で、フロントエンドは React + TypeScript（Vite）。

## できること

- リポジトリを開く（手元のフォルダーを選ぶか、URL や自分がオーナーの GitHub のリポジトリ一覧から clone する）
- 変更のステージ・コミット・リバートと、コミットツリーの表示
- ブランチの作成（ワークツリーで作業し、PR のマージ後に片付けられる）
- push・pull・force push・ベースブランチのマージ
- GitHub での PR の作成とリポジトリの作成（`gh` を使う）
- Claude Code によるコミットメッセージと PR の文面の生成、チャットでの相談
- 秘密情報を含みそうなファイルをコミットする前の警告
- おすすめのリポジトリ設定（PR 必須のルールセット、スカッシュマージ、.gitignore、GAS の CI・CD など）を 1 つずつ有効化
- [clasp](https://github.com/google/clasp) を使った Google Apps Script の開発（GAS への反映・取り込み）
  - GAS は開いているリポジトリの `gas/{project}/` に取り込むか新しく作る。1 つのリポジトリに複数置け、GAS のファイルは `gas/{project}/src/` に入る
  - リポジトリ直下に `.clasp.json` があるリポジトリも、そのまま扱える
  - 同じ GAS のファイルを、ドキュメントごとに紐づく別々の GAS にも反映できる（「反映先を追加」）。
    反映先は `.clasp.json` の横に置く `.clasp.{name}.json` で、「GAS に反映」はすべての反映先にまとめて反映する
- 初回起動時のセットアップ（git・gh・Claude Code のインストールとログイン。macOS は Homebrew、Windows は winget で入れる）
- アップデート（起動時と「設定」→「アップデートを確認…」で新しいリリースを確かめ、入れ替えて起動し直す。
  macOS は dmg の中の `.app` と差し替え、Windows はインストーラーを黙って流す）

macOS と Windows（10 以降の x64。ARM 版の Windows ではエミュレーションで動く）で動く。

## インストール

### macOS

ターミナルで次を実行すると、最新リリースを `/Applications` にインストールする
（書き込めないときは `~/Applications`）。

```sh
curl -fsSL https://raw.githubusercontent.com/noi/hidume/main/install.sh | sh
```

curl でダウンロードしたものには隔離属性が付かないので、Gatekeeper に止められずにそのまま開ける。
入れ先を変えたいときは `HIDUME_INSTALL_DIR` を指定する。

```sh
curl -fsSL https://raw.githubusercontent.com/noi/hidume/main/install.sh | HIDUME_INSTALL_DIR=~/Applications sh
```

[Releases](https://github.com/noi/hidume/releases) から dmg をダウンロードして入れてもよい（初回は後述の
Gatekeeper の手順が必要）。

### Windows

コマンドプロンプトか PowerShell で次を実行すると、最新リリースを `%LOCALAPPDATA%\Programs\hidume` にインストールする。
管理者の権限は要らず、スタートメニューとデスクトップにショートカットができる。

```bat
powershell -c "irm https://raw.githubusercontent.com/noi/hidume/main/install.ps1 | iex"
```

PowerShell でダウンロードしたものには「インターネットから来た」印が付かないので、SmartScreen に止められずにそのまま入る。
特定のリリース（プレリリースなど）を入れたいときは、環境変数 `HIDUME_VERSION` にタグを入れる。

```bat
powershell -c "Set-Item Env:HIDUME_VERSION v1.2.3-rc.1; irm https://raw.githubusercontent.com/noi/hidume/main/install.ps1 | iex"
```

cmd の `set` で入れてもよいが、PowerShell の `set` は環境変数ではなく PowerShell の変数を作る（`Set-Variable`）ので効かない。
上のように `Set-Item Env:` を使えば、cmd と PowerShell のどちらでも同じ 1 行で動く（`$` を使うと、PowerShell から打ったときに
外側の PowerShell が `"` の中を先に展開してしまう）。

[Releases](https://github.com/noi/hidume/releases) から `hidume-<タグ>-windows-amd64-installer.exe` をダウンロードして
実行してもよい。署名していないので、初回は Microsoft Defender SmartScreen に「Windows によって PC が保護されました」と
止められる。「詳細情報」を押してから「実行」を押すと進める。

## 使うもの

アプリが呼び出す外部のコマンド。初回のセットアップで入れられる。

- [git](https://git-scm.com/)
- [GitHub CLI（gh）](https://cli.github.com/)
- [Claude Code](https://claude.com/claude-code)
- Google Apps Script を扱うときは Node.js と clasp

設定や会話の記録は `os.UserConfigDir()` の下の `hidume/` に保存する（macOS なら `~/Library/Application Support/hidume/`、
Windows なら `%APPDATA%\hidume\`）。

## 開発

### 必要なもの

- Go 1.25 以上
- Node.js / npm
- Wails CLI: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`

環境チェックは `wails doctor`。

### 起動

```sh
make        # = make dev（wails dev）
```

Vite のホットリロード付きで起動する。ブラウザから Go のメソッドを呼びたい場合は http://localhost:34115 を開く。

### ビルド

```sh
make build  # = wails build
```

成果物は `build/bin/` に出力される。Windows 向けのインストーラーは、Windows で [NSIS](https://nsis.sourceforge.io/)
を入れてから `wails build -platform windows/amd64 -nsis` で作る。

### リリース

semver のタグ（`v1.2.3`、プレリリースなら `v1.2.3-rc.1`）を push すると、GitHub Actions が
macOS 向け（Universal）と Windows 向け（x64）にビルドして、`hidume-<タグ>-macos-universal.dmg` と
`hidume-<タグ>-windows-amd64-installer.exe` を添付した Release を作る。

```sh
git tag v0.1.0
git push origin v0.1.0
```

Claude Code の `/hidume-release` を使うと、前回のタグからの変更をまとめてバージョンの候補を出し、
選んだタグを `origin/main` に切って push し、ワークフローの完了まで見届ける。

署名と公証はしていないので、ダウンロードしたアプリは初回に Gatekeeper に止められる。次のどちらかで開けるようになる。

- システム設定の「プライバシーとセキュリティ」で、「"hidume" は Mac を保護するためにブロックされました」の横の
  「このまま開く」を押す（止められてから 1 時間ほどしか表示されない）
- `xattr -dr com.apple.quarantine /Applications/hidume.app` で隔離属性を外す

macOS 15 以降は、Finder で右クリックして「開く」を選んでも開けない。

ビルドのときにタグのバージョンを `main.version` に埋め込み、アプリはそれと GitHub の最新リリース（プレリリースは除く）を
比べてアップデートを知らせる。アップデートでは Release の dmg やインストーラーを GitHub が出すチェックサムで確かめてから、
macOS では動いている `.app` を入れ替えて起動し直す。Windows では動いている `hidume.exe` を上書きできないので、
アプリが終わってから PowerShell がインストーラーを `/S`（画面なし）で流し、起動し直す。`make build` など手元のビルドはバージョンが空なので、アップデートを確かめない。

### テスト

```sh
go test ./...
```

`main.go` が `frontend/dist` を埋め込むので、一度もビルドしていないときは先に `make build` か
`cd frontend && npm install && npm run build` でフロントエンドをビルドしておく。

テストの一部は sh で書いた偽の clasp を使うので、macOS か Linux で流す。Windows 向けのコードは
`GOOS=windows go vet ./...` で、macOS からもコンパイルと静的な検査ができる。

## 構成

| パス | 内容 |
| --- | --- |
| `main.go` | アプリのエントリポイント（ウィンドウ設定・バインド） |
| `app.go` | フロントエンドから呼び出す Go のメソッド（リポジトリ・ステージ・コミットなど） |
| `branch.go` / `merge.go` / `push.go` / `force.go` | ブランチとワークツリー、マージ、push まわり |
| `github.go` | GitHub の PR とリポジトリ（`gh` 経由） |
| `chat.go` / `commitmsg.go` / `prmsg.go` | Claude Code とのチャット、コミットメッセージと PR の文面の生成 |
| `clasp.go` | Google Apps Script（clasp）との連携 |
| `setup.go` / `setup_{darwin,windows,other}.go` | 初回のセットアップ（OS ごとの道具の入れ方とターミナルの開き方） |
| `updater.go` / `updater_{darwin,windows,other}.go` | GitHub の Release からのアップデート |
| `proc.go` / `proc_{windows,other}.go` | 外部のコマンドの起動（Windows でコンソールのウィンドウを出さない） |
| `install.sh` / `install.ps1` | 最新リリースを 1 行で入れるインストールスクリプト（macOS / Windows） |
| `config.go` / `history.go` | 設定と作業履歴の保存 |
| `frontend/` | React + TypeScript のフロントエンド |
| `frontend/wailsjs/` | Wails が自動生成する Go バインディング（手で編集しない） |
| `assets/mascot/` | ヒヅメくんのドット絵と、それを生成するスクリプト |
| `build/` | アイコンや Info.plist、Windows のインストーラー（NSIS）などのパッケージング設定 |
| `wails.json` | Wails のプロジェクト設定 |

## ライセンス

[MIT License](LICENSE)
