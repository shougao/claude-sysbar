# claude-sysbar

[English](README.md) | [简体中文](README.zh-CN.md) | 日本語 | [한국어](README.ko.md) | [Deutsch](README.de.md) | [Português](README.pt-BR.md) | [Español](README.es.md)

[![CI](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml/badge.svg)](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/shougao/claude-sysbar)](https://github.com/shougao/claude-sysbar/releases) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Claude Code のステータスライン（statusline）ツールです。CPU・メモリ・ディスクの使用量と、5 時間制限・7 日間制限の残量を表示します。macOS、Linux、Windows に対応しています。

![CPU・メモリ・ディスクの使用量と Claude の残り利用枠を表示する Claude Code のステータスライン](docs/assets/status-line.svg)

## 特徴

- 5 秒ごとに更新します。
- 5 時間制限、7 日間制限、コンテキストの残量を `5h`、`7d`、`ctx` として表示します。それ以外のパーセント値は使用率です。
- 常に 1 行に収まります。ターミナルの幅に入りきらない項目は表示しません。
- パーセント値を緑・黄・赤で色分けします。使用率は 70% 以上で黄、90% 以上で赤、残量は 30% 以下で黄、10% 以下で赤になります。
- 小さなプログラム 1 つだけで動作し、ランタイムのインストールも常駐プロセスも不要です。
- ローカルで動作し、ネットワーク通信もトークンの消費もありません。
- 既存のステータスラインを無断で置き換えることはありません。

## インストール

macOS、Linux（Ubuntu でテスト）、Windows 向けのビルド済みプログラムを、x64 と arm64 で提供しています。

**macOS と Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.sh | bash
```

**Windows（PowerShell）**

```powershell
irm https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.ps1 | iex
```

スクリプトはダウンロードしたファイルの SHA-256 チェックサムを検証し、プログラムを `~/.claude/bin` に配置して、Claude Code の設定に追加します。アップグレードするには、もう一度実行してください。

**Homebrew（macOS と Linux）**

```bash
brew install shougao/tap/claude-sysbar
claude-sysbar install
```

2 つ目のコマンドで、プログラムを Claude Code の設定に追加します。アップグレードするには `brew upgrade claude-sysbar` を実行してください。Homebrew でインストールした場合は、このページの `~/.claude/bin/claude-sysbar` を `claude-sysbar` に読み替えてください。

[Releases](https://github.com/shougao/claude-sysbar/releases) からアーカイブをダウンロードすることもできます。

## 使い方

ステータスラインは Claude Code の下部に表示されます。システム情報の部分はターミナルでも確認できます（Windows でのプログラム名は `claude-sysbar.exe` です）。

```console
$ ~/.claude/bin/claude-sysbar
cpu 16% · mem 27/48g 57% · disk 289/460g 63%
```

別のステータスラインがすでに設定されている場合、インストーラーは変更しません。置き換えるには次を実行します。

```bash
~/.claude/bin/claude-sysbar install --force
```

インストール済みのバージョンを確認します。

```bash
~/.claude/bin/claude-sysbar --version
```

## 設定

| 項目 | 既定値 | 意味 |
|---|---|---|
| `settings.json` の `statusLine.refreshInterval` | `5` | 更新間隔（秒） |
| 環境変数 `NO_COLOR` | 未設定 | `1` にすると色を無効にします |
| 環境変数 `CLAUDE_CONFIG_DIR` | `~/.claude` | `settings.json` があるフォルダー |

## 変更される内容

- `~/.claude/settings.json` に `statusLine` を追加します。変更前に、同じ場所へバックアップを保存します。
- 直前の CPU の計測値を、ユーザーのキャッシュディレクトリ内の `claude-sysbar` フォルダーに保存します。

## アンインストール

**macOS と Linux**

```bash
~/.claude/bin/claude-sysbar uninstall
rm ~/.claude/bin/claude-sysbar
```

**Windows（PowerShell）**

```powershell
~/.claude/bin/claude-sysbar.exe uninstall
Remove-Item ~/.claude/bin/claude-sysbar.exe
```

**Homebrew（macOS と Linux）**

```bash
claude-sysbar uninstall
brew uninstall claude-sysbar
```

## 類似ツール

claude-sysbar は、システムの使用量と Claude の残り利用枠を 1 行に表示し、設定は不要です。目的によっては、次のツールのほうが適しています。

- [ccstatusline](https://github.com/sirmalloc/ccstatusline): テーマ、レイアウトの変更、モデルや git の情報が必要な場合。
- [Claude HUD](https://github.com/jarrodwatts/claude-hud): 実行中のツール、エージェント、ToDo の進捗も表示するプラグインです。
- [understatus](https://github.com/ictechgy/understatus): システムの使用量に加えて、テーマ、バッテリー、ネットワークに対応しています。macOS 専用です。

## トラブルシューティング

- **CPU が `--` と表示される：** 使用率は 2 回の計測値の差から求めるため、最初の更新では値がありません。次の更新で表示されます。
- **`5h` や `7d` が表示されない:** Claude Code がこの情報を提供するのは、Pro、Max、Ultra プランで、セッション内の最初の応答を受け取った後だけです。プランにない制限は表示しません。ターミナルの幅が狭い場合も、入りきらない項目は省略します。
- **残量が最新でないように見える:** 表示しているのは現在のセッションの情報です。ほかのウィンドウでの使用量は、次の応答まで反映されないことがあります。
- **ステータスラインが空白になる：** Claude Code は信頼済みのフォルダーでのみ表示します。組織が管理する設定で無効になっている場合もあります。
- **一時的に消える：** 権限の確認中やヘルプメニューの表示中は、Claude Code が非表示にします。
- **セキュリティ警告が表示される：** このプログラムはコード署名されていません。macOS では、ブラウザーでダウンロードせずにインストールコマンドを使用してください。各リリースには `checksums.txt` が含まれています。
- **macOS のアクティビティモニタとメモリの値が異なる：** このツールは、空きメモリと非アクティブメモリを除くすべてを使用中として数えます。
- **WSL：** 表示されるのは Windows ではなく、WSL 仮想マシンの値です。

## コントリビューション

Issue と Pull Request を歓迎します。`go.mod` に記載されたバージョンの Go が必要です。

```bash
git clone https://github.com/shougao/claude-sysbar.git
cd claude-sysbar
go test ./...
CGO_ENABLED=0 go build -o claude-sysbar .
```

## サポート

claude-sysbar がお役に立ちましたら、コーヒー 1 杯分のご支援をいただけると励みになります。

[![Ko-fi](https://img.shields.io/badge/Ko--fi-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/yamada219)

## ライセンス

[MIT](LICENSE)
