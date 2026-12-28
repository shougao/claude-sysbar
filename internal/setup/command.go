// Package setup adds the status line to Claude Code's settings and removes it.
package setup

import (
	"fmt"
	"regexp"
	"strings"
)

const name = "claude-sysbar"

var safePath = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./~-]+$`)

// CommandFor returns the settings.json command that runs exe.
func CommandFor(goos, exe, home string) (string, error) {
	if goos == "windows" {
		return windowsCommand(exe, home)
	}
	// Homebrew deletes the versioned Cellar directory on upgrade; its bin link stays.
	if prefix, _, ok := strings.Cut(exe, "/Cellar/"+name+"/"); ok {
		exe = prefix + "/bin/" + name
	}
	if safePath.MatchString(exe) {
		return exe, nil
	}
	return "'" + strings.ReplaceAll(exe, "'", `'\''`) + "'", nil
}

// windowsCommand avoids quotes: Claude Code uses Git Bash or PowerShell, and
// PowerShell prints a quoted path instead of running it.
func windowsCommand(exe, home string) (string, error) {
	path := strings.ReplaceAll(exe, `\`, "/")
	home = strings.TrimSuffix(strings.ReplaceAll(home, `\`, "/"), "/") + "/"
	if len(path) > len(home) && strings.EqualFold(path[:len(home)], home) {
		path = "~/" + path[len(home):]
	}
	if !safePath.MatchString(path) {
		return "", fmt.Errorf("the path %s contains characters that Claude Code cannot run on Windows; move the program to %%USERPROFILE%%\\.claude\\bin and try again", exe)
	}
	return path, nil
}

// IsOurs reports whether command runs this program and nothing else.
func IsOurs(command string) bool {
	path := strings.TrimSpace(command)
	if len(path) >= 2 && path[0] == '\'' && path[len(path)-1] == '\'' {
		path = strings.ReplaceAll(path[1:len(path)-1], `'\''`, "'")
	} else if !safePath.MatchString(path) {
		return false
	}
	base := path[strings.LastIndex(path, "/")+1:]
	return base == name || strings.EqualFold(base, name+".exe")
}
