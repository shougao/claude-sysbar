# claude-sysbar

在 [Claude Code](https://code.claude.com) 底部状态栏显示 CPU、内存和硬盘使用量，每 5 秒刷新一次。
支持 macOS、Ubuntu 和 Windows（x64 / arm64），不需要安装其他运行环境。

*Shows CPU, memory and disk usage in the Claude Code status line on macOS, Ubuntu and Windows.*

```
CPU 4% │ MEM 21.6/48G 45% │ DISK 288/460G 63%
```

低于 70% 为绿色，70–89% 为黄色，90% 以上为红色。

## 安装

**macOS / Ubuntu**

```bash
curl -fsSL https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.sh | bash
```

**Windows（PowerShell）**

```powershell
irm https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.ps1 | iex
```

**Homebrew**

```bash
brew install shougao/tap/claude-sysbar
claude-sysbar install
```

安装时会先备份 `settings.json`。如果你已经配置了其他状态栏，不会被覆盖，终端会显示替换用的命令。

## 升级

重新运行安装命令；Homebrew 用户运行 `brew upgrade claude-sysbar`。

## 卸载

```bash
~/.claude/bin/claude-sysbar uninstall   # Windows：~/.claude/bin/claude-sysbar.exe uninstall
```

然后删除该程序文件。Homebrew 用户先运行 `claude-sysbar uninstall`，再运行 `brew uninstall claude-sysbar`。

## 常见问题

- **CPU 显示 `--`**：CPU 使用率要对比两次采样，第一次刷新或间隔超过 30 秒时没有数据，下次刷新就会显示。
- **状态栏空白**：当前目录需要先在 Claude Code 中设为信任。公司统一管理的设置也可能禁用状态栏。
- **状态栏暂时消失**：出现权限确认或帮助菜单时，Claude Code 会隐藏状态栏。
- **系统安全提示**：程序没有代码签名。Windows SmartScreen 或杀毒软件可能报警；在 macOS 上用浏览器下载的文件可能被拦截，
  建议改用上面的安装命令。每个版本都附有 `checksums.txt`，也可以自己从源码编译。
- **macOS 内存与“活动监视器”不一致**：两者统计口径不同，这里是总内存减去空闲和非活跃内存。
- **WSL**：显示的是 WSL 虚拟机的数据，不是 Windows 主机的。
- **硬盘**：显示用户主目录所在的磁盘。
- **不要颜色**：设置环境变量 `NO_COLOR=1`。

程序不常驻后台、不联网，也不消耗 token。

## 从源码编译

需要 `go.mod` 中指定的 Go 版本。

```bash
CGO_ENABLED=0 go build -o claude-sysbar .
go test ./...
```

## 许可证

[MIT](LICENSE)
