# 剩余额度与更轻的样式

**目的**：在状态栏看到 Claude 额度还剩多少；让状态栏看起来不比 Claude Code 自己的文字大。

## 效果

```
cpu 8% · mem 30/48g 62% · disk 297/460g 64% · 5h 76% left (2h13m) · 7d 59% left (3d4h) · ctx 92% left
```

终端里字号统一，程序不能调小，所以改用小写和 `·`。10 及以上的容量取整，10 以下保留一位小数。

## 方案

- **读取 Claude Code 经 stdin 传入的会话 JSON（采用）**：有文档，不联网，不需要凭证。
- 请求 Anthropic 查询额度：要读登录凭证并联网，不适合分发。
- 统计本机聊天记录：不知道上限，算不出剩余。

## 规则

- 字段：`rate_limits.five_hour`、`rate_limits.seven_day`（`used_percentage`、`resets_at` 秒）、`context_window.used_percentage`。
- 缺失、为 null、非数字或已过重置时间的项目不显示。没有 5h 限制的账号（已验证的 Ultra）不显示 5h。
- 全部放在一行。可用宽度为 `COLUMNS` − 4（Claude Code 提供 `COLUMNS`，官方建议留 4 列）。按 cpu、mem、disk、5h、7d、ctx 的顺序放入，放不下的整项跳过，后面放得下的仍显示。没有有效的 `COLUMNS` 时不限宽。
- 剩余 = 100 − 已用，限制在 0–100，向下取整，不夸大余量。
- 剩余高于 30% 绿，30% 及以下黄，10% 及以下红。
- 括号内是距重置的时间；没有重置时间就省略括号。
- stdin 是终端时不读；读取最多等 500 ms。JSON 无效时电脑指标照常显示，始终以 0 退出。

## 步骤

1. `internal/session`：`Parse([]byte, time.Time) Usage`，含测试。
2. `render`：`Line(metrics.Snapshot, session.Usage, time.Time, width int, color bool) string`，含测试。
3. `main`：读取 stdin 和 `COLUMNS`，含不关闭的管道测试。
4. 7 种语言 README 与示例图。

**不做**：Fable 每周限制（文档未列出该字段）、绝对 token 数、自定义格式。
