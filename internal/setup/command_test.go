package setup

import "testing"

func TestCommandFor(t *testing.T) {
	cases := []struct{ goos, exe, home, want string }{
		{"darwin", "/Users/a/.claude/bin/claude-sysbar", "/Users/a", "/Users/a/.claude/bin/claude-sysbar"},
		{"linux", "/home/a b/bin/claude-sysbar", "/home/a b", "'/home/a b/bin/claude-sysbar'"},
		{"linux", "/home/o'x/claude-sysbar", "/home/o'x", `'/home/o'\''x/claude-sysbar'`},
		{"darwin", "/opt/homebrew/Cellar/claude-sysbar/0.0.1/bin/claude-sysbar", "/Users/a", "/opt/homebrew/bin/claude-sysbar"},
		{"windows", `C:\Users\First Last\.claude\bin\claude-sysbar.exe`, `C:\Users\First Last`, "~/.claude/bin/claude-sysbar.exe show"},
		{"windows", `c:\users\First Last\.claude\bin\claude-sysbar.exe`, `C:\Users\First Last`, "~/.claude/bin/claude-sysbar.exe show"},
		// Absolute when possible: Git Bash expands ~ from HOME, which may differ from USERPROFILE.
		{"windows", `C:\Users\a\.claude\bin\claude-sysbar.exe`, `C:\Users\a`, "C:/Users/a/.claude/bin/claude-sysbar.exe"},
		{"windows", `D:\tools\claude-sysbar.exe`, `C:\Users\a`, "D:/tools/claude-sysbar.exe"},
	}
	for _, c := range cases {
		got, err := CommandFor(c.goos, c.exe, c.home)
		if err != nil || got != c.want {
			t.Errorf("%s: got %q %v, want %q", c.exe, got, err, c.want)
		}
		if !IsOurs(got) {
			t.Errorf("IsOurs(%q) = false", got)
		}
	}
	for _, exe := range []string{`D:\my tools\claude-sysbar.exe`, `C:\Users\a\my tools\claude-sysbar.exe`} {
		if got, err := CommandFor("windows", exe, `C:\Users\a`); err == nil {
			t.Errorf("%s: want error, got %q", exe, got)
		}
	}
}

func TestProgram(t *testing.T) {
	for in, want := range map[string]string{
		"~/.claude/bin/claude-sysbar.exe show": "~/.claude/bin/claude-sysbar.exe",
		"'/home/a b/claude-sysbar'":            "'/home/a b/claude-sysbar'",
	} {
		if got := Program(in); got != want {
			t.Errorf("Program(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsOursRejectsOthers(t *testing.T) {
	for _, c := range []string{"", "foo | claude-sysbar", "my-claude-sysbar", "~/.claude/statusline.sh", "claude-sysbar && rm x", "/x/claude-sysbar/run.sh", "claude-sysbar install", "mine show"} {
		if IsOurs(c) {
			t.Errorf("IsOurs(%q) = true", c)
		}
	}
}
