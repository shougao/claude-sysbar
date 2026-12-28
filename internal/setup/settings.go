package setup

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	"github.com/shougao/claude-sysbar/internal/atomicfile"
)

const refreshSeconds = 5

var bom = []byte("\xef\xbb\xbf")

// Result describes what a call did; Backup is empty when none was made.
type Result struct {
	Changed bool
	Backup  string
}

// ConflictError reports a status line that belongs to something else.
type ConflictError struct{ Command string }

func (e *ConflictError) Error() string {
	return "another status line is already configured: " + e.Command
}

type settings struct {
	path   string // symlinks resolved
	raw    []byte // as on disk
	body   []byte // without BOM
	perm   fs.FileMode
	exists bool
}

func load(path string) (*settings, error) {
	s := &settings{path: path, body: []byte("{}\n"), perm: 0o600}
	resolved, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) {
		if _, err := os.Lstat(path); err == nil {
			return nil, fmt.Errorf("%s is a broken symbolic link", path)
		}
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	s.path = resolved
	info, err := os.Stat(resolved)
	if err != nil {
		return nil, err
	}
	if s.raw, err = os.ReadFile(resolved); err != nil {
		return nil, err
	}
	s.exists, s.perm = true, info.Mode().Perm()
	body := bytes.TrimPrefix(s.raw, bom)
	if len(bytes.TrimSpace(body)) == 0 {
		return s, nil
	}
	if !gjson.ValidBytes(body) || !gjson.ParseBytes(body).IsObject() {
		return nil, fmt.Errorf("%s is not a valid JSON object; it was not changed", path)
	}
	s.body = body
	return s, nil
}

func (s *settings) save(body []byte, now time.Time) (Result, error) {
	var out bytes.Buffer
	if bytes.HasPrefix(s.raw, bom) {
		out.Write(bom)
	}
	if err := json.Indent(&out, bytes.TrimSpace(body), "", "  "); err != nil {
		return Result{}, err
	}
	// sjson drops whatever follows the closing brace.
	out.Write(s.body[len(bytes.TrimRight(s.body, " \t\r\n")):])
	var r Result
	if s.exists {
		var err error
		if r.Backup, err = s.backup(now); err != nil {
			return Result{}, fmt.Errorf("back up settings: %w", err)
		}
	} else if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return Result{}, err
	}
	if err := atomicfile.Write(s.path, out.Bytes(), s.perm); err != nil {
		return r, err
	}
	r.Changed = true
	return r, nil
}

// backup copies the original file to a new name, never over an earlier backup.
func (s *settings) backup(now time.Time) (string, error) {
	base := s.path + ".claude-sysbar-" + now.Format("20060102-150405")
	path := base + ".bak"
	for n := 2; ; n++ {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, s.perm)
		if errors.Is(err, fs.ErrExist) {
			path = fmt.Sprintf("%s-%d.bak", base, n)
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(s.raw)
		return path, errors.Join(err, f.Close())
	}
}

// Install makes command the status line in the settings file at path. It
// returns a *ConflictError instead of replacing someone else's unless force.
func Install(path, command string, force bool, now time.Time) (Result, error) {
	s, err := load(path)
	if err != nil {
		return Result{}, err
	}
	line := gjson.GetBytes(s.body, "statusLine")
	current := line.Get("command").String()
	configured := line.Exists() && line.Type != gjson.Null
	ours := configured && IsOurs(current)

	var body []byte
	switch {
	case ours && current == command:
		return Result{}, nil
	case ours:
		body, err = sjson.SetBytes(s.body, "statusLine.command", command)
	case configured && !force:
		if current == "" {
			current = line.Raw
		}
		return Result{}, &ConflictError{Command: current}
	default:
		body, err = sjson.SetBytes(s.body, "statusLine", struct {
			Type            string `json:"type"`
			Command         string `json:"command"`
			RefreshInterval int    `json:"refreshInterval"`
		}{"command", command, refreshSeconds})
	}
	if err != nil {
		return Result{}, err
	}
	return s.save(body, now)
}

// Uninstall removes the status line if it is ours.
func Uninstall(path string, now time.Time) (Result, error) {
	s, err := load(path)
	if err != nil {
		return Result{}, err
	}
	if !IsOurs(gjson.GetBytes(s.body, "statusLine.command").String()) {
		return Result{}, nil
	}
	body, err := sjson.DeleteBytes(s.body, "statusLine")
	if err != nil {
		return Result{}, err
	}
	return s.save(body, now)
}
