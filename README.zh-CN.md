# claude-sysbar

[English](README.md) | 简体中文 | [日本語](README.ja.md) | [한국어](README.ko.md) | [Deutsch](README.de.md) | [Português](README.pt-BR.md) | [Español](README.es.md)

[![CI](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml/badge.svg)](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/shougao/claude-sysbar)](https://github.com/shougao/claude-sysbar/releases) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Claude Code 状态栏（statusline）工具：显示 CPU、内存、硬盘使用量，以及 5 小时和 7 天额度的剩余量，支持 macOS、Linux 和 Windows。

![显示 CPU、内存、硬盘使用量和 Claude 剩余额度的 Claude Code 状态栏](docs/assets/status-line.svg)

## 功能

- 每 5 秒刷新一次。
- 显示 5 小时额度、7 天额度和上下文的剩余量，即 `5h`、`7d` 和 `ctx`。其他百分比是使用量。
- 始终只占一行，终端宽度不够时，放不下的项目不显示。
- 百分比按高低显示绿、黄、红三色：使用量 70% 起为黄色，90% 起为红色；剩余量 30% 及以下为黄色，10% 及以下为红色。
- 只有一个小程序，不需要安装运行环境，也不常驻后台。
- 完全在本地运行，不联网，不消耗 token。
- 不会擅自替换你已有的状态栏。

## 安装

提供 macOS、Linux（在 Ubuntu 上测试）和 Windows 的预编译程序，支持 x64 和 arm64。

**macOS 和 Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.sh | bash
```

**Windows（PowerShell）**

```powershell
irm https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.ps1 | iex
```

脚本会核对下载文件的 SHA-256 校验值，把程序安装到 `~/.claude/bin`，并写入 Claude Code 设置。升级时重新运行即可。

**Homebrew（macOS 和 Linux）**

```bash
brew install shougao/tap/claude-sysbar
claude-sysbar install
```

第二条命令会把程序写入 Claude Code 设置。升级时运行 `brew upgrade claude-sysbar`。通过 Homebrew 安装时，请把本页中的 `~/.claude/bin/claude-sysbar` 换成 `claude-sysbar`。

也可以从 [Releases](https://github.com/shougao/claude-sysbar/releases) 下载压缩包。

## 使用

状态栏显示在 Claude Code 底部。也可以在终端里查看其中的系统部分（Windows 上的程序名是 `claude-sysbar.exe`）：

```console
$ ~/.claude/bin/claude-sysbar
cpu 16% · mem 27/48g 57% · disk 289/460g 63%
```

如果你已经配置了其他状态栏，安装程序不会改动它。需要替换时运行：

```bash
~/.claude/bin/claude-sysbar install --force
```

查看已安装的版本：

```bash
~/.claude/bin/claude-sysbar --version
```

## 配置

| 选项 | 默认值 | 含义 |
|---|---|---|
| `settings.json` 中的 `statusLine.refreshInterval` | `5` | 刷新间隔（秒） |
| 环境变量 `NO_COLOR` | 未设置 | 设为 `1` 时不显示颜色 |
| 环境变量 `CLAUDE_CONFIG_DIR` | `~/.claude` | `settings.json` 所在的目录 |

## 会改动什么

- 在 `~/.claude/settings.json` 中添加 `statusLine`，改动前会在同一目录保存备份。
- 在用户缓存目录的 `claude-sysbar` 文件夹中保存上一次的 CPU 读数。

## 卸载

**macOS 和 Linux**

```bash
~/.claude/bin/claude-sysbar uninstall
rm ~/.claude/bin/claude-sysbar
```

**Windows（PowerShell）**

```powershell
~/.claude/bin/claude-sysbar.exe uninstall
Remove-Item ~/.claude/bin/claude-sysbar.exe
```

**Homebrew（macOS 和 Linux）**

```bash
claude-sysbar uninstall
brew uninstall claude-sysbar
```

## 同类工具

claude-sysbar 把系统使用量和 Claude 剩余额度放在一行，不需要配置。以下情况更适合用其他工具：

- [ccstatusline](https://github.com/sirmalloc/ccstatusline)：需要主题、自定义布局、模型和 git 信息。
- [Claude HUD](https://github.com/jarrodwatts/claude-hud)：以插件形式提供，还能显示正在运行的工具、agent 和待办进度。
- [understatus](https://github.com/ictechgy/understatus)：显示系统使用量，并提供主题、电池和网络信息，仅支持 macOS。

## 常见问题

- **CPU 显示 `--`：** 使用率由前后两次读数相减得出，所以第一次刷新没有数值，下一次就会显示。
- **没有显示 `5h` 或 `7d`：** 只有 Pro、Max 和 Ultra 套餐在会话中收到第一次回复后，Claude Code 才会提供这些数据。套餐没有的限制不会显示。终端较窄时，放不下的项目也会省略。
- **额度看起来不是最新的：** 数据来自当前会话，其他窗口的用量可能要等当前会话下一次回复后才会反映出来。
- **状态栏是空白的：** Claude Code 只在你信任的目录中显示状态栏。组织统一管理的设置也可能禁用它。
- **状态栏短暂消失：** 出现权限确认或帮助菜单时，Claude Code 会隐藏它。
- **系统弹出安全警告：** 程序没有代码签名。在 macOS 上请使用安装命令，不要用浏览器下载。每个版本都附有 `checksums.txt`。
- **macOS 上的内存与“活动监视器”不一致：** 本工具统计的是除空闲和非活跃内存以外的全部内存。
- **WSL：** 显示的是 WSL 虚拟机的数据，不是 Windows 的。

## 参与贡献

欢迎提交 issue 和 pull request。需要安装 `go.mod` 中指定的 Go 版本。

```bash
git clone https://github.com/shougao/claude-sysbar.git
cd claude-sysbar
go test ./...
CGO_ENABLED=0 go build -o claude-sysbar .
```

## 支持项目

如果 claude-sysbar 对你有帮助，可以请我喝杯咖啡。

[![Ko-fi](https://img.shields.io/badge/Ko--fi-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/yamada219)

## 许可证

[MIT](LICENSE)
