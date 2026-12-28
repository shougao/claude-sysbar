# claude-sysbar 设计文档

日期：2026-12-28　状态：已确认　首个版本：v0.0.1　仓库：https://github.com/shougao/claude-sysbar

标注「建议」的是设计者的提议，其余为已讨论确定的内容。

## 目标

在 Claude Code 底部状态栏显示 CPU、内存、硬盘使用量，每 5 秒刷新。
放在 GitHub 上分发，macOS、Ubuntu、Windows 的 Claude Code 用户都能用，不需要安装运行环境。

```
CPU 4% │ MEM 21.6/48G 45% │ DISK 288/460G 63%
```

**第一版不做**：主题、自定义格式、自动更新、代码签名、winget、Homebrew 官方仓库、模型/token 等会话信息。

**不能出现**：覆盖用户已有的状态栏；损坏 `settings.json`；常驻后台进程；联网或上报数据（安装脚本下载除外）。

## 方案选择

| 方案 | 取舍 | 结论 |
|---|---|---|
| Go 单文件程序 | 无需运行环境、启动快、共用主逻辑；要多平台编译 | **选定** |
| Node 单文件 | 代码最少；原生安装的 Claude Code 不附带 Node | 未选 |
| Bash + PowerShell | 不用编译；两套实现，PowerShell 启动慢 | 未选 |

## 运行流程

1. Claude Code 按 `statusLine` 配置运行程序：会话启动、有新消息等事件时，以及每 5 秒。
2. 程序采集三项指标，向 stdout 输出一行，以 0 退出。stdin 的会话 JSON 不使用。
3. 上一次未结束又有新触发时，Claude Code 会取消上一次，所以程序不得等待采样。目标耗时低于 100ms（建议）。

## 命令

| 命令 | 行为 |
|---|---|
| `claude-sysbar` | 输出状态栏 |
| `claude-sysbar install [--force]` | 写入配置 |
| `claude-sysbar uninstall` | 移除自己写入的配置 |
| `claude-sysbar --version` | 版本号，编译时注入 |

## 采集

使用 `gopsutil` v4，`CGO_ENABLED=0`。

- **CPU**：读取累计时间，与状态文件中的上次计数相减：`1 − 空闲增量 ÷ 总增量`。Linux 的 iowait 计为空闲（建议）。
  总计数自行求和，不用库的 `Total()`：Linux 的 guest 已含在 user 中，Windows 的 irq 已含在 system 中，避免重复计算。
- **内存**：使用 `gopsutil` 的 Used 和 Total。macOS 上与「活动监视器」有偏差，已说明，第一版接受。
- **硬盘**：用户主目录所在卷，已用 = 总量 − 可用量。
- 容量按 1024 进制，标为 `G`。
- 某项失败显示 `--`，其他项照常，仍以 0 退出。

**CPU 状态文件**（以下均为建议）
- 位置：`os.UserCacheDir()/claude-sysbar/cpu.json`，内容为时间、总计数、空闲计数、上次百分比。所有会话共用。
- 距上次不足 1 秒：直接显示上次百分比，不更新文件。
- 没有文件、文件损坏、超过 30 秒或计数变小（重启）：显示 `--` 并写入新基准。
- 先写临时文件再重命名，避免多会话同时写坏。写入失败不影响输出。

## 显示

低于 70% 绿色，70–89% 黄色，90% 以上红色，只给百分比上色。设置了 `NO_COLOR` 时不输出颜色（建议）。

## 安装与卸载

配置文件为 `~/.claude/settings.json`；设置了 `CLAUDE_CONFIG_DIR` 时用该目录（建议）。

```json
"statusLine": {
  "type": "command",
  "command": "<程序路径>",
  "refreshInterval": 5
}
```

- 没有 `statusLine`：备份后写入。文件不存在则新建。
- 已是 claude-sysbar：更新路径。
- 是别的状态栏：不修改，打印现有命令，以非 0 退出。`--force` 时备份后替换。
- JSON 无法解析：不修改，报错退出。
- 其他字段及其顺序保持不变。备份名为 `settings.json.claude-sysbar-<时间>.bak`。
- `uninstall` 只在 `statusLine` 属于 claude-sysbar 时移除它，不自动还原备份。
- 判断归属：命令的程序文件名为 `claude-sysbar` 或 `claude-sysbar.exe`。
- macOS/Linux 写绝对路径，含特殊字符时加单引号。
- Windows 上 Claude Code 可能用 Git Bash 或 PowerShell 执行命令，带引号的路径在 PowerShell 中不会运行。
  因此写不带引号的正斜杠绝对路径；路径含空格或特殊字符且在用户主目录下时，改写成 `~/.claude/bin/claude-sysbar.exe show`（带参数是为了避免 Git Bash 提前展开 `~` 后按空格拆开）；
  仍不可用则报错并提示换位置。优先绝对路径，是因为 Git Bash 的 `~` 取自 `HOME`，可能与用户主目录不同。
- Homebrew：路径在 `<前缀>/Cellar/` 下时，写入 `<前缀>/bin/claude-sysbar`，避免升级后失效。

## 分发

### GitHub Releases
推送 `v*` tag 后，GitHub Actions 先测试，再用 GoReleaser 发布：
darwin、linux、windows 各 amd64 和 arm64。Windows 用 zip，其余用 tar.gz，附 `checksums.txt`。

### 安装脚本
`install.sh`（macOS/Ubuntu）和 `install.ps1`（Windows）：识别系统和架构，下载最新版，核对 SHA-256，
放到 `~/.claude/bin/`，再运行 `install`。校验失败即停止，不留下程序。重新运行即升级。
用户已有其他状态栏时：保留程序，不改配置，打印可直接执行的 `install --force` 命令，以非 0 退出。

### Homebrew
- 用户：`brew install shougao/tap/claude-sysbar`，再运行 `claude-sysbar install`。
- 仓库 `shougao/homebrew-tap`，文件 `Formula/claude-sysbar.rb`，覆盖 macOS 和 Linux 的 amd64/arm64。
- 使用 Formula 而非 Cask，避免未签名程序被隔离拦截。发布后由 Actions 用模板填入版本和 SHA-256 并推送。
- 需要 Secret `HOMEBREW_TAP_TOKEN`：fine-grained token，仅限该仓库的 Contents 读写。
- 未设置该 Secret 时跳过此步，不影响 Releases（建议）。
- Formula 只提示、不修改用户配置。卸载时先运行 `claude-sysbar uninstall`，再 `brew uninstall`。

## 代码结构

```
main.go                      命令入口
internal/metrics/            采集与 CPU 状态文件
internal/render/             格式与颜色
internal/setup/              读写 settings.json
install.sh  install.ps1
packaging/homebrew/          Formula 模板
.goreleaser.yaml
.github/workflows/           ci.yml、release.yml
README.md  LICENSE（MIT）
```

## 测试

- 单元测试：CPU 差值及各种边界、格式和颜色阈值、配置的全部安装/卸载情况。
- CI 在 macOS、Ubuntu、Windows 上运行测试，并实际运行程序两次，检查输出和退出码。Windows 上分别用 Git Bash 和 PowerShell 执行写入的命令。
- 安装脚本在三个系统上测试，包括校验失败的情况。

## README 须说明

未签名程序的系统提示及处理方法；WSL 显示的是虚拟机数据；macOS 内存数值的偏差；第一次刷新 CPU 显示 `--`；
权限确认时状态栏会暂时隐藏；未信任的目录中状态栏为空白；受管设置可能禁用状态栏；源码编译方法。

## 发布前仓库所有者要做的

1. 创建公开仓库 `shougao/homebrew-tap`。
2. 创建并设置 `HOMEBREW_TAP_TOKEN`。
3. 确保推送账号对 `shougao/claude-sysbar` 有写权限。

## 留给实现者

具体依赖版本、JSON 编辑库、内部接口、脚本和工作流细节。
