package render

import (
	"strings"
	"testing"

	"github.com/shougao/claude-sysbar/internal/metrics"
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
	want := "CPU 4% │ MEM 21.6/48G 45% │ DISK 288/460G 63%"
	if got := Line(s, false); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestLineMissing(t *testing.T) {
	if got, want := Line(metrics.Snapshot{}, true), "CPU -- │ MEM -- │ DISK --"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSmallMemoryKeepsDecimal(t *testing.T) {
	used, total := 3.1*g, 7.7*g
	s := metrics.Snapshot{Mem: &metrics.Usage{Used: uint64(used), Total: uint64(total)}}
	if got := Line(s, false); !strings.Contains(got, "MEM 3.1/7.7G 40%") {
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
		if got := Line(metrics.Snapshot{CPU: pct(c.v)}, true); !strings.HasPrefix(got, "CPU "+c.want) {
			t.Errorf("%v: got %q", c.v, got)
		}
	}
}
