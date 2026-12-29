# claude-sysbar

English | [简体中文](README.zh-CN.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Deutsch](README.de.md) | [Português](README.pt-BR.md) | [Español](README.es.md)

[![CI](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml/badge.svg)](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/shougao/claude-sysbar)](https://github.com/shougao/claude-sysbar/releases) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Claude Code statusline: CPU, memory, disk and remaining 5-hour and 7-day usage limits, on macOS, Linux and Windows.

![Claude Code status line showing CPU, memory, disk and remaining Claude limits](docs/assets/status-line.svg)

## Features

- Refreshes every 5 seconds.
- Shows what is left of your 5-hour limit, 7-day limit and context: `5h`, `7d` and `ctx`. The other percentages are what is used.
- Stays on one line: items that do not fit the terminal width are left out.
- Colors each percentage green, yellow or red. Usage turns yellow at 70% and red at 90%; what is left turns yellow at 30% and red at 10%.
- One small program with no runtime to install and no background process.
- Runs locally: no network access and no tokens used.
- Never replaces an existing status line unless you ask it to.

## Install

Prebuilt for macOS, Linux (tested on Ubuntu) and Windows, on x64 and arm64.

**macOS and Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.sh | bash
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.ps1 | iex
```

The script verifies the download's SHA-256 checksum, installs the program in `~/.claude/bin` and adds it to your Claude Code settings. To upgrade, run it again.

**Homebrew (macOS and Linux)**

```bash
brew install shougao/tap/claude-sysbar
claude-sysbar install
```

The second command adds the program to your Claude Code settings. To upgrade, run `brew upgrade claude-sysbar`. With Homebrew, use `claude-sysbar` wherever this page shows `~/.claude/bin/claude-sysbar`.

You can also download an archive from [Releases](https://github.com/shougao/claude-sysbar/releases).

## Usage

The status line appears at the bottom of Claude Code. To see the system part in a terminal (on Windows, the program is `claude-sysbar.exe`):

```console
$ ~/.claude/bin/claude-sysbar
cpu 16% · mem 27/48g 57% · disk 289/460g 63%
```

If you already have a different status line, the installer leaves it alone. To replace it, run:

```bash
~/.claude/bin/claude-sysbar install --force
```

To check the installed version:

```bash
~/.claude/bin/claude-sysbar --version
```

## Configuration

| Option | Default | Meaning |
|---|---|---|
| `statusLine.refreshInterval` in `settings.json` | `5` | Seconds between refreshes |
| `NO_COLOR` environment variable | not set | Set to `1` to turn colors off |
| `CLAUDE_CONFIG_DIR` environment variable | `~/.claude` | Folder that contains `settings.json` |

## What it changes

- Adds `statusLine` to `~/.claude/settings.json`, after saving a backup beside it.
- Stores the last CPU reading in a `claude-sysbar` folder in your user cache directory.

## Uninstall

**macOS and Linux**

```bash
~/.claude/bin/claude-sysbar uninstall
rm ~/.claude/bin/claude-sysbar
```

**Windows (PowerShell)**

```powershell
~/.claude/bin/claude-sysbar.exe uninstall
Remove-Item ~/.claude/bin/claude-sysbar.exe
```

**Homebrew (macOS and Linux)**

```bash
claude-sysbar uninstall
brew uninstall claude-sysbar
```

## Alternatives

claude-sysbar shows system usage and remaining Claude limits on one line, with nothing to configure. Another tool may suit you better:

- [ccstatusline](https://github.com/sirmalloc/ccstatusline): themes, custom layouts, model and git information.
- [Claude HUD](https://github.com/jarrodwatts/claude-hud): a plugin that also shows running tools, agents and todo progress.
- [understatus](https://github.com/ictechgy/understatus): system usage with themes, battery and network, on macOS only.

## Troubleshooting

- **CPU shows `--`:** usage is the difference between two readings, so the first refresh has no value. It appears on the next one.
- **`5h` or `7d` is missing:** Claude Code provides these only on Pro, Max and Ultra plans, after the first reply in a session. A limit your plan does not have is not shown. In a narrow terminal, items are also left out to fit.
- **The limits look out of date:** they come from the session you are in, so usage in other windows may not show until its next reply.
- **The status line is blank:** Claude Code shows it only in folders you trust. Settings managed by your organization can also disable it.
- **It disappears for a moment:** Claude Code hides it during permission prompts and in the help menu.
- **Your system shows a security warning:** the program is not code-signed. On macOS, use the install command instead of a browser download. Every release includes `checksums.txt`.
- **Memory differs from Activity Monitor on macOS:** this tool counts everything except free and inactive memory.
- **WSL:** the numbers describe the WSL virtual machine, not Windows.

## Contributing

Issues and pull requests are welcome. You need the Go version listed in `go.mod`.

```bash
git clone https://github.com/shougao/claude-sysbar.git
cd claude-sysbar
go test ./...
CGO_ENABLED=0 go build -o claude-sysbar .
```

## Support

If claude-sysbar is useful to you, you can buy me a coffee.

[![Ko-fi](https://img.shields.io/badge/Ko--fi-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/yamada219)

## License

[MIT](LICENSE)
