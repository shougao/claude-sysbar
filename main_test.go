package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tidwall/gjson"
)

func call(args ...string) (int, string, string) {
	return callWith(strings.NewReader(""), args...)
}

// Test runners may set COLUMNS.
func TestMain(m *testing.M) {
	os.Unsetenv("COLUMNS")
	os.Exit(m.Run())
}

func callWith(stdin io.Reader, args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(args, stdin, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRender(t *testing.T) {
	t.Setenv("CLAUDE_SYSBAR_CACHE_DIR", t.TempDir())
	t.Setenv("NO_COLOR", "1")
	code, out, _ := call()
	if code != 0 || !strings.HasPrefix(out, "cpu --") || strings.Count(out, " · ") != 2 || strings.Count(out, "\n") != 1 {
		t.Errorf("code %d, out %q", code, out)
	}
	if strings.Contains(out, "\x1b") {
		t.Error("NO_COLOR ignored")
	}
	if code, shown, _ := call("show"); code != 0 || strings.Count(shown, " · ") != 2 {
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
	if code != 0 || !strings.Contains(out, "cpu --") || strings.Contains(out, "mem --") || strings.Contains(out, "disk --") {
		t.Errorf("code %d, out %q", code, out)
	}
}

func TestRenderSession(t *testing.T) {
	t.Setenv("CLAUDE_SYSBAR_CACHE_DIR", t.TempDir())
	t.Setenv("NO_COLOR", "1")
	code, out, _ := callWith(strings.NewReader(`{"context_window":{"used_percentage":8}}`), "show")
	if code != 0 || !strings.HasSuffix(out, " · ctx 92% left\n") || !strings.HasPrefix(out, "cpu ") {
		t.Errorf("code %d, out %q", code, out)
	}
	if code, out, _ := callWith(strings.NewReader("broken")); code != 0 || strings.Count(out, " · ") != 2 {
		t.Errorf("broken input: code %d, out %q", code, out)
	}
}

func TestRenderFitsTerminal(t *testing.T) {
	t.Setenv("CLAUDE_SYSBAR_CACHE_DIR", t.TempDir())
	t.Setenv("NO_COLOR", "1")
	for columns, want := range map[string]string{"10": "cpu --\n", "9": "\n"} {
		t.Setenv("COLUMNS", columns)
		if _, out, _ := call(); out != want {
			t.Errorf("COLUMNS=%s: got %q, want %q", columns, out, want)
		}
	}
	for _, columns := range []string{"", "0", "-3", "wide"} {
		t.Setenv("COLUMNS", columns)
		if _, out, _ := call(); strings.Count(out, " · ") != 2 {
			t.Errorf("COLUMNS=%q: got %q", columns, out)
		}
	}
}

func TestRenderDoesNotWaitForOpenStdin(t *testing.T) {
	t.Setenv("CLAUDE_SYSBAR_CACHE_DIR", t.TempDir())
	r, w := io.Pipe()
	defer w.Close()
	done := make(chan string, 1)
	go func() {
		_, out, _ := callWith(r)
		done <- out
	}()
	select {
	case out := <-done:
		if !strings.HasPrefix(out, "cpu ") {
			t.Errorf("out %q", out)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("still waiting for stdin")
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
