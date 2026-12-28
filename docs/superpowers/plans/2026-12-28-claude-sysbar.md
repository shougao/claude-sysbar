# claude-sysbar Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship v0.0.1 of a single-binary status line for Claude Code showing CPU, memory and disk usage on macOS, Ubuntu and Windows.

**Architecture:** Claude Code runs the binary every 5 s; it samples through gopsutil, prints one line and exits. CPU usage is the delta against counters kept in a small state file. `install`/`uninstall` edit `settings.json`; GoReleaser, two install scripts and a Homebrew tap distribute it.

**Tech Stack:** Go 1.27, gopsutil v4.26.11, sjson v1.2.12, gjson v1.22.2, GoReleaser v2, GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-12-28-claude-sysbar-design.md`

## Global Constraints

- Module `github.com/shougao/claude-sysbar`; first version `v0.0.1`; MIT.
- `CGO_ENABLED=0`; darwin/linux/windows × amd64/arm64.
- Rendering always exits 0; no daemon, no network, no waiting for a sample.
- Never overwrite another status line without `--force`; never change a `settings.json` that cannot be parsed.

## Review Focus

- `settings.json` is a symlink (dotfiles): the target is updated and the link survives. (Task 3)
- `settings.json` has a UTF-8 BOM (Windows editors): it is accepted and the BOM kept. (Task 3)
- `"statusLine": null` or an empty file: treated as not configured. (Task 3)
- Clock moved backwards or corrupt state file: `--` once, then recovery. (Task 1)
- State directory not writable: memory and disk still render. (Task 4)

---

### Task 1: Metrics

**Files:** Create `go.mod`, `internal/metrics/cpu.go`, `internal/metrics/metrics.go`; Test `internal/metrics/cpu_test.go`, `internal/metrics/metrics_test.go`

**Interfaces — Produces:**
- `type CPUTimes struct{ Total, Idle float64 }`
- `func sumTimes(goos string, t cpu.TimesStat) CPUTimes`
- `func CPUPercent(statePath string, now time.Time, cur CPUTimes) (float64, bool)`; false means show `--`
- `type Usage struct{ Used, Total uint64 }`
- `type Snapshot struct{ CPU *float64; Mem, Disk *Usage }`; nil means unavailable
- `func Collect(statePath string, now time.Time) Snapshot`

- [ ] Write failing tests. `sumTimes`: linux excludes guest/guestNice and counts iowait as idle; windows excludes irq. `CPUPercent`: first run false; total +100/idle +75 after 5 s gives 25; under 1 s repeats the last value and leaves the file unchanged; over 30 s, total decreasing, clock backwards, and corrupt file each give false and then recover; idle decreasing clamps to 100; unwritable path does not panic.
- [ ] `go test ./internal/metrics` fails to compile.
- [ ] Implement. State is JSON, written to a temp file and renamed. Disk used = total − available for the home directory's volume.
- [ ] Tests pass; commit.

### Task 2: Render

**Files:** Create `internal/render/render.go`; Test `internal/render/render_test.go`

**Interfaces — Consumes:** `metrics.Snapshot`. **Produces:** `func Line(s metrics.Snapshot, color bool) string`

- [ ] Write failing tests: exact line `CPU 4% │ MEM 21.6/48G 45% │ DISK 288/460G 63%`; missing parts render `CPU --`; values under 100 G use one decimal with `.0` trimmed, others are integers; colour of the rounded percent is green at 69, yellow at 70 and 89, red at 90; no escapes when `color` is false.
- [ ] Run, see failure, implement, see pass, commit.

### Task 3: Setup

**Files:** Create `internal/setup/command.go`, `internal/setup/settings.go`; Test `internal/setup/command_test.go`, `internal/setup/settings_test.go`

**Interfaces — Produces:**
- `func CommandFor(goos, exe, home string) (string, error)`
- `func IsOurs(command string) bool`
- `type ConflictError struct{ Command string }`
- `func Install(path, command string, force bool, now time.Time) (Result, error)`, `Result{Changed bool; Backup string}`
- `func Uninstall(path string, now time.Time) (Result, error)`

- [ ] Write failing tests. `CommandFor`: unix path plain; with space single-quoted; Cellar path becomes `<prefix>/bin/claude-sysbar`; Windows under home becomes `~/.claude/bin/claude-sysbar.exe` even when the home contains a space; Windows elsewhere uses forward slashes; elsewhere with a space is an error. `IsOurs`: round-trips every `CommandFor` output; false for `foo | claude-sysbar`, `my-claude-sysbar`, empty.
- [ ] Settings tests: missing, empty and null cases install; key order and other values survive; backup equals the original; foreign status line gives `ConflictError` with bytes unchanged; `force` replaces; ours updates only `command`; same command changes nothing; invalid JSON and a non-object top level are errors with bytes unchanged; symlink and BOM preserved; file mode preserved; uninstall removes ours only.
- [ ] Run, see failure, implement with gjson/sjson then `json.Indent` (two spaces), see pass, commit.

### Task 4: CLI

**Files:** Create `main.go`; Test `main_test.go`

**Interfaces — Produces:** `func run(args []string, stdout, stderr io.Writer) int`; `var version = "dev"` set by `-X main.version`

- [ ] Write failing tests: render exits 0 with three segments, also with an unwritable cache; `NO_COLOR` removes escapes; `--version`; unknown argument exits 2; install conflict exits 3 and prints a runnable `install --force` command; install then uninstall under `CLAUDE_CONFIG_DIR`.
- [ ] Run, see failure, implement, see pass, commit.

### Task 5: Install scripts

**Files:** Create `install.sh`, `install.ps1`; Test `scripts/test-install.sh`, `scripts/test-install.ps1`

**Interfaces — Consumes:** release assets `claude-sysbar_<os>_<arch>.tar.gz|zip`, `checksums.txt`; exit code 3. **Produces:** `CLAUDE_SYSBAR_BASE_URL` override for tests; default `https://github.com/shougao/claude-sysbar/releases/latest/download`.

- [ ] Write tests that serve locally built assets: fresh install, upgrade, bad checksum leaves no binary, conflict keeps the binary and settings and exits non-zero.
- [ ] Implement. `install.sh` wraps everything in `main` so a truncated download runs nothing. `install.ps1` uses `throw`, never `exit`, because `iex` would close the user's window.
- [ ] Tests pass; commit.

### Task 6: Release, Homebrew, CI, docs

**Files:** Create `.goreleaser.yaml`, `packaging/homebrew/render.sh`, `packaging/homebrew/claude-sysbar.rb.tmpl`, `.github/workflows/ci.yml`, `.github/workflows/release.yml`, `README.md`, `LICENSE`, `.gitignore`; Test `scripts/test-formula.sh`

- [ ] Formula test: rendering from a sample `checksums.txt` leaves no placeholder, has four matching hashes, passes `ruby -c`; a missing hash fails.
- [ ] CI: vet and test on three systems, run the binary twice, script tests, and on Windows run the installed command through Git Bash and PowerShell.
- [ ] Release on `v*`: test, GoReleaser, then the tap push, skipped when `HOMEBREW_TAP_TOKEN` is unset.
- [ ] Validate with `goreleaser check` and a snapshot build; commit.
