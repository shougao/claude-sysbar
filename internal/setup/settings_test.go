package setup

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/tidwall/gjson"
)

const cmd = "/home/a/.claude/bin/claude-sysbar"

var now = time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

func write(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
	return p
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func checkInstalled(t *testing.T, p string) {
	t.Helper()
	s := strings.TrimPrefix(read(t, p), "\ufeff")
	if !gjson.Valid(s) {
		t.Fatalf("invalid JSON: %s", s)
	}
	if gjson.Get(s, "statusLine.type").String() != "command" ||
		gjson.Get(s, "statusLine.command").String() != cmd ||
		gjson.Get(s, "statusLine.refreshInterval").Int() != 5 {
		t.Fatalf("not installed: %s", s)
	}
}

func TestInstallMissingFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "new", "settings.json")
	r, err := Install(p, cmd, false, now)
	if err != nil || !r.Changed || r.Backup != "" {
		t.Fatalf("%+v %v", r, err)
	}
	checkInstalled(t, p)
}

func TestInstallUnconfigured(t *testing.T) {
	for name, in := range map[string]string{"empty": "", "blank": " \n", "object": "{}", "null": `{"statusLine": null}`} {
		t.Run(name, func(t *testing.T) {
			p := write(t, in)
			if _, err := Install(p, cmd, false, now); err != nil {
				t.Fatal(err)
			}
			checkInstalled(t, p)
		})
	}
}

func TestInstallKeepsEverythingElse(t *testing.T) {
	in := "{\n  \"zeta\": 1.50,\n  \"alpha\": {\n    \"b\": \"<&>\",\n    \"a\": []\n  }\n}\n"
	p := write(t, in)
	r, err := Install(p, cmd, false, now)
	if err != nil {
		t.Fatal(err)
	}
	checkInstalled(t, p)
	if want := strings.TrimSuffix(in, "\n}\n") + ",\n  \"statusLine\": {"; !strings.HasPrefix(read(t, p), want) {
		t.Errorf("content disturbed:\n%s", read(t, p))
	}
	if read(t, r.Backup) != in {
		t.Error("backup differs from original")
	}
	if want := "settings.json.claude-sysbar-20261228-120000.bak"; filepath.Base(r.Backup) != want {
		t.Errorf("backup name %s", r.Backup)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o640 {
			t.Errorf("mode %v", fi.Mode())
		}
	}
	if _, err := Uninstall(p, now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if read(t, p) != in {
		t.Errorf("uninstall did not restore:\n%s", read(t, p))
	}
}

func TestInstallConflict(t *testing.T) {
	for _, in := range []string{
		`{"statusLine":{"type":"command","command":"~/mine.sh"}}`,
		`{"statusLine":{"type":"other"}}`,
	} {
		p := write(t, in)
		_, err := Install(p, cmd, false, now)
		var c *ConflictError
		if !errors.As(err, &c) {
			t.Fatalf("err = %v", err)
		}
		if read(t, p) != in {
			t.Error("file changed on conflict")
		}
		r, err := Install(p, cmd, true, now)
		if err != nil || read(t, r.Backup) != in {
			t.Fatalf("force: %+v %v", r, err)
		}
		checkInstalled(t, p)
	}
}

func TestInstallUpdatesOnlyOurCommand(t *testing.T) {
	p := write(t, `{"statusLine":{"type":"command","command":"/old/claude-sysbar","refreshInterval":10,"padding":1}}`)
	if r, err := Install(p, cmd, false, now); err != nil || !r.Changed {
		t.Fatalf("%+v %v", r, err)
	}
	s := read(t, p)
	if gjson.Get(s, "statusLine.command").String() != cmd || gjson.Get(s, "statusLine.refreshInterval").Int() != 10 || gjson.Get(s, "statusLine.padding").Int() != 1 {
		t.Errorf("got %s", s)
	}
	if r, err := Install(p, cmd, false, now); err != nil || r.Changed || r.Backup != "" {
		t.Errorf("second install: %+v %v", r, err)
	}
}

func TestInvalidFilesAreUntouched(t *testing.T) {
	for _, in := range []string{"{oops", "[]", `"x"`, "{} // comment"} {
		p := write(t, in)
		if _, err := Install(p, cmd, true, now); err == nil {
			t.Errorf("%q: install succeeded", in)
		}
		if _, err := Uninstall(p, now); err == nil {
			t.Errorf("%q: uninstall succeeded", in)
		}
		if read(t, p) != in {
			t.Errorf("%q changed", in)
		}
	}
}

func TestBOMKept(t *testing.T) {
	p := write(t, "\ufeff{\"a\":1}")
	if _, err := Install(p, cmd, false, now); err != nil {
		t.Fatal(err)
	}
	checkInstalled(t, p)
	if !strings.HasPrefix(read(t, p), "\ufeff{") {
		t.Error("BOM lost")
	}
}

func TestSymlinkSurvives(t *testing.T) {
	target := write(t, `{"a":1}`)
	link := filepath.Join(t.TempDir(), "settings.json")
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	if _, err := Install(link, cmd, false, now); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(link); fi.Mode()&os.ModeSymlink == 0 {
		t.Error("symlink replaced")
	}
	checkInstalled(t, target)
}

func TestUninstallLeavesOthers(t *testing.T) {
	in := `{"statusLine":{"type":"command","command":"~/mine.sh"}}`
	p := write(t, in)
	if r, err := Uninstall(p, now); err != nil || r.Changed || read(t, p) != in {
		t.Errorf("%+v %v", r, err)
	}
	if r, err := Uninstall(filepath.Join(t.TempDir(), "none.json"), now); err != nil || r.Changed {
		t.Errorf("missing: %+v %v", r, err)
	}
}

func TestBackupsInTheSameSecondAreKept(t *testing.T) {
	in := `{"statusLine":{"type":"command","command":"mine.sh"}}`
	p := write(t, in)
	first, err := Install(p, cmd, true, now)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Uninstall(p, now)
	if err != nil {
		t.Fatal(err)
	}
	if first.Backup == second.Backup || read(t, first.Backup) != in {
		t.Errorf("first backup lost: %s, %s", first.Backup, second.Backup)
	}
}
