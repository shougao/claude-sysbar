package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

func call(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRender(t *testing.T) {
	t.Setenv("CLAUDE_SYSBAR_CACHE_DIR", t.TempDir())
	t.Setenv("NO_COLOR", "1")
	code, out, _ := call()
	if code != 0 || !strings.HasPrefix(out, "CPU --") || strings.Count(out, "│") != 2 || strings.Count(out, "\n") != 1 {
		t.Errorf("code %d, out %q", code, out)
	}
	if strings.Contains(out, "\x1b") {
		t.Error("NO_COLOR ignored")
	}
	if code, shown, _ := call("show"); code != 0 || strings.Count(shown, "│") != 2 {
		t.Errorf("show: code %d, out %q", code, shown)
	}
	t.Setenv("NO_COLOR", "")
	if _, out, _ := call(); !strings.Contains(out, "\x1b[") {
		t.Errorf("no color in %q", out)
	}
}

func TestRenderWithUnwritableCache(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_SYSBAR_CACHE_DIR", file)
	code, out, _ := call()
	if code != 0 || !strings.Contains(out, "CPU --") || strings.Contains(out, "MEM --") || strings.Contains(out, "DISK --") {
		t.Errorf("code %d, out %q", code, out)
	}
}

func TestVersionAndUsage(t *testing.T) {
	if code, out, _ := call("--version"); code != 0 || out != "claude-sysbar dev\n" {
		t.Errorf("%d %q", code, out)
	}
	for _, args := range [][]string{{"bogus"}, {"install", "--bogus"}, {"uninstall", "--force"}} {
		if code, _, errOut := call(args...); code != 2 || !strings.Contains(errOut, "Usage") {
			t.Errorf("%v: %d %q", args, code, errOut)
		}
	}
}

func TestInstallCycle(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	exe := filepath.Join(t.TempDir(), "claude-sysbar")
	old := executable
	executable = func() (string, error) { return exe, nil }
	t.Cleanup(func() { executable = old })
	path := filepath.Join(dir, "settings.json")

	if code, _, errOut := call("install"); code != 0 {
		t.Fatalf("install: %d %s", code, errOut)
	}
	b, _ := os.ReadFile(path)
	if !strings.HasSuffix(gjson.GetBytes(b, "statusLine.command").String(), "/claude-sysbar") {
		t.Fatalf("settings: %s", b)
	}
	if code, _, _ := call("uninstall"); code != 0 {
		t.Fatal("uninstall failed")
	}
	if b, _ = os.ReadFile(path); gjson.GetBytes(b, "statusLine").Exists() {
		t.Errorf("settings: %s", b)
	}

	if err := os.WriteFile(path, []byte(`{"statusLine":{"type":"command","command":"mine.sh"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := call("install")
	if code != 3 || !strings.Contains(errOut, "mine.sh") || !strings.Contains(errOut, "/claude-sysbar install --force") {
		t.Errorf("conflict: %d %q", code, errOut)
	}
	if code, _, _ := call("install", "--force"); code != 0 {
		t.Errorf("force: %d", code)
	}
}
