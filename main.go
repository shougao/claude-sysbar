// Command claude-sysbar prints system usage and the remaining Claude limits for
// the Claude Code status line.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"time"

	"github.com/shougao/claude-sysbar/internal/metrics"
	"github.com/shougao/claude-sysbar/internal/render"
	"github.com/shougao/claude-sysbar/internal/session"
	"github.com/shougao/claude-sysbar/internal/setup"
)

// version is set by the release build.
var version = "dev"

var executable = os.Executable

const usage = `Usage:
  claude-sysbar [show]             print the status line
  claude-sysbar install [--force]  add it to the Claude Code settings
  claude-sysbar uninstall          remove it from the Claude Code settings
  claude-sysbar --version          print the version

--force replaces a different status line; the old settings are backed up.
`

// Exit codes. The install scripts rely on exitConflict.
const (
	exitError    = 1
	exitUsage    = 2
	exitConflict = 3
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	switch {
	case len(args) == 0, slices.Equal(args, []string{"show"}):
		// Claude Code blanks the status line on failure, so always succeed.
		input := readSession(stdin)
		now := time.Now()
		s := metrics.Collect(statePath(), now)
		fmt.Fprintln(stdout, render.Line(s, session.Parse(input, now), now, lineWidth(), os.Getenv("NO_COLOR") == ""))
		return 0
	case slices.Equal(args, []string{"install"}):
		return install(false, stdout, stderr)
	case slices.Equal(args, []string{"install", "--force"}):
		return install(true, stdout, stderr)
	case slices.Equal(args, []string{"uninstall"}):
		return uninstall(stdout, stderr)
	case slices.Equal(args, []string{"--version"}):
		fmt.Fprintln(stdout, "claude-sysbar", version)
		return 0
	case slices.Equal(args, []string{"--help"}), slices.Equal(args, []string{"-h"}):
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprint(stderr, usage)
	return exitUsage
}

// readSession returns the session JSON that Claude Code writes to stdin. It
// gives up when run by hand, where stdin is a terminal or never closes.
func readSession(stdin io.Reader) []byte {
	if f, ok := stdin.(*os.File); ok {
		if info, err := f.Stat(); err != nil || info.Mode()&os.ModeCharDevice != 0 {
			return nil
		}
	}
	done := make(chan []byte, 1)
	go func() {
		b, _ := io.ReadAll(stdin)
		done <- b
	}()
	select {
	case b := <-done:
		return b
	case <-time.After(500 * time.Millisecond):
		return nil
	}
}

// lineWidth returns the room for the status line, or 0 if it is unknown.
// Claude Code sets COLUMNS and uses four of the columns itself.
func lineWidth() int {
	columns, err := strconv.Atoi(os.Getenv("COLUMNS"))
	if err != nil || columns <= 0 {
		return 0
	}
	return max(columns-4, 1)
}

func install(force bool, stdout, stderr io.Writer) int {
	path, home, err := settingsPath()
	if err != nil {
		return fail(stderr, err)
	}
	exe, err := executable()
	if err != nil {
		return fail(stderr, err)
	}
	command, err := setup.CommandFor(runtime.GOOS, exe, home)
	if err != nil {
		return fail(stderr, err)
	}
	r, err := setup.Install(path, command, force, time.Now())
	var conflict *setup.ConflictError
	if errors.As(err, &conflict) {
		fmt.Fprintf(stderr, "claude-sysbar: %v\nNothing was changed. To replace it, run:\n  %s install --force\n", err, setup.Program(command))
		return exitConflict
	}
	if err != nil {
		return fail(stderr, err)
	}
	if !r.Changed {
		fmt.Fprintln(stdout, "Already installed in", path)
		return 0
	}
	fmt.Fprintln(stdout, "Status line added to", path)
	printBackup(stdout, r)
	return 0
}

func uninstall(stdout, stderr io.Writer) int {
	path, _, err := settingsPath()
	if err != nil {
		return fail(stderr, err)
	}
	r, err := setup.Uninstall(path, time.Now())
	if err != nil {
		return fail(stderr, err)
	}
	if !r.Changed {
		fmt.Fprintln(stdout, "claude-sysbar is not configured in", path)
		return 0
	}
	fmt.Fprintln(stdout, "Status line removed from", path)
	printBackup(stdout, r)
	return 0
}

func printBackup(w io.Writer, r setup.Result) {
	if r.Backup != "" {
		fmt.Fprintln(w, "Previous settings saved as", r.Backup)
	}
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "claude-sysbar:", err)
	return exitError
}

func settingsPath() (path, home string, err error) {
	home, err = os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	dir := os.Getenv("CLAUDE_CONFIG_DIR")
	if dir == "" {
		dir = filepath.Join(home, ".claude")
	}
	return filepath.Join(dir, "settings.json"), home, nil
}

func statePath() string {
	dir := os.Getenv("CLAUDE_SYSBAR_CACHE_DIR")
	if dir == "" {
		base, err := os.UserCacheDir()
		if err != nil {
			base = os.TempDir()
		}
		dir = filepath.Join(base, "claude-sysbar")
	}
	return filepath.Join(dir, "cpu.json")
}
