package render

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/shougao/claude-sysbar/internal/metrics"
	"github.com/shougao/claude-sysbar/internal/session"
)

const g = 1 << 30

func pct(v float64) *float64 { return &v }

func TestLinePlain(t *testing.T) {
	memUsed := 21.6 * g
	s := metrics.Snapshot{
		CPU:  pct(4.2),
		Mem:  &metrics.Usage{Used: uint64(memUsed), Total: 48 * g},
		Disk: &metrics.Usage{Used: 288 * g, Total: 460 * g},
	}
	want := "cpu 4% · mem 22/48g 45% · disk 288/460g 63%"
	if got := Line(s, session.Usage{}, time.Time{}, 0, false); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestLineMissing(t *testing.T) {
	if got, want := Line(metrics.Snapshot{}, session.Usage{}, time.Time{}, 0, true), "cpu -- · mem -- · disk --"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSmallMemoryKeepsDecimal(t *testing.T) {
	used, total := 3.1*g, 7.7*g
	s := metrics.Snapshot{Mem: &metrics.Usage{Used: uint64(used), Total: uint64(total)}}
	if got := Line(s, session.Usage{}, time.Time{}, 0, false); !strings.Contains(got, "mem 3.1/7.7g 40%") {
		t.Errorf("got %q", got)
	}
}

func TestColorThresholds(t *testing.T) {
	const green, yellow, red = "\x1b[32m", "\x1b[33m", "\x1b[31m"
	for _, c := range []struct {
		v    float64
		want string
	}{
		{69.4, green + "69%\x1b[0m"},
		{69.6, yellow + "70%\x1b[0m"},
		{89.4, yellow + "89%\x1b[0m"},
		{89.6, red + "90%\x1b[0m"},
	} {
		if got := Line(metrics.Snapshot{CPU: pct(c.v)}, session.Usage{}, time.Time{}, 0, true); !strings.HasPrefix(got, "cpu "+c.want) {
			t.Errorf("%v: got %q", c.v, got)
		}
	}
}

const none = "cpu -- · mem -- · disk --"

func TestLineLeft(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	in := func(left int, d time.Duration) *session.Quota {
		return &session.Quota{Left: left, ResetsAt: now.Add(d)}
	}
	for _, c := range []struct {
		u    session.Usage
		want string
	}{
		{session.Usage{FiveHour: in(76, 2*time.Hour+13*time.Minute), SevenDay: in(59, 76*time.Hour), Context: &session.Quota{Left: 92}},
			" · 5h 76% left (2h13m) · 7d 59% left (3d4h) · ctx 92% left"},
		{session.Usage{SevenDay: in(59, 13*time.Minute+59*time.Second)}, " · 7d 59% left (13m)"},
		{session.Usage{FiveHour: in(5, 20*time.Second)}, " · 5h 5% left (<1m)"},
	} {
		if got := Line(metrics.Snapshot{}, c.u, now, 0, false); got != none+c.want {
			t.Errorf("got  %q\nwant %q", got, none+c.want)
		}
	}
}

func TestLeftColors(t *testing.T) {
	for left, code := range map[int]string{31: "32", 30: "33", 11: "33", 10: "31", 0: "31"} {
		got := Line(metrics.Snapshot{}, session.Usage{Context: &session.Quota{Left: left}}, time.Time{}, 0, true)
		if !strings.Contains(got, "ctx \x1b["+code+"m") {
			t.Errorf("%d: got %q", left, got)
		}
	}
}

// Colors take no room, and an item is shown whole or not at all.
func TestLineFitsWidth(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	u := session.Usage{
		SevenDay: &session.Quota{Left: 59, ResetsAt: now.Add(76 * time.Hour)},
		Context:  &session.Quota{Left: 92},
	}
	const week, ctx = " · 7d 59% left (3d4h)", " · ctx 92% left"
	for _, c := range []struct {
		width int
		want  string
	}{
		{61, none + week + ctx},
		{60, none + week},
		{46, none + week},
		{45, none + ctx},
		{40, none + ctx},
		{39, none},
		{24, "cpu -- · mem --"},
		{3, ""},
	} {
		if got := Line(metrics.Snapshot{}, u, now, c.width, false); got != c.want {
			t.Errorf("%d: got %q, want %q", c.width, got, c.want)
		}
		colored := Line(metrics.Snapshot{}, u, now, c.width, true)
		if got := regexp.MustCompile("\x1b\\[[0-9]+m").ReplaceAllString(colored, ""); got != c.want {
			t.Errorf("%d colored: got %q, want %q", c.width, got, c.want)
		}
	}
}
