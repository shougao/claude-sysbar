package metrics

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

var t0 = time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

func TestSumTimes(t *testing.T) {
	in := cpu.TimesStat{User: 10, System: 20, Idle: 30, Nice: 1, Iowait: 4, Irq: 2, Softirq: 3, Steal: 5, Guest: 7, GuestNice: 1}
	if got, want := sumTimes("linux", in), (CPUTimes{Total: 75, Idle: 34}); got != want {
		t.Errorf("linux = %+v, want %+v", got, want)
	}
	win := cpu.TimesStat{User: 10, System: 20, Idle: 30, Irq: 2}
	if got, want := sumTimes("windows", win), (CPUTimes{Total: 60, Idle: 30}); got != want {
		t.Errorf("windows = %+v, want %+v", got, want)
	}
}

func statePath(t *testing.T) string {
	return filepath.Join(t.TempDir(), "claude-sysbar", "cpu.json")
}

func expect(t *testing.T, path string, at time.Duration, cur CPUTimes, want float64, wantOK bool) {
	t.Helper()
	got, ok := CPUPercent(path, t0.Add(at), cur)
	if ok != wantOK || (ok && math.Abs(got-want) > 0.001) {
		t.Fatalf("at %v: got %v %v, want %v %v", at, got, ok, want, wantOK)
	}
}

func TestCPUPercentDelta(t *testing.T) {
	p := statePath(t)
	expect(t, p, 0, CPUTimes{1000, 800}, 0, false)
	expect(t, p, 5*time.Second, CPUTimes{1100, 875}, 25, true)
	expect(t, p, 10*time.Second, CPUTimes{1200, 975}, 0, true)
}

func TestCPUPercentRepeatsWithinOneSecond(t *testing.T) {
	p := statePath(t)
	expect(t, p, 0, CPUTimes{1000, 800}, 0, false)
	expect(t, p, 500*time.Millisecond, CPUTimes{1010, 800}, 0, false)
	expect(t, p, 5*time.Second, CPUTimes{1100, 875}, 25, true)
	before, _ := os.ReadFile(p)
	expect(t, p, 5500*time.Millisecond, CPUTimes{1110, 875}, 25, true)
	after, _ := os.ReadFile(p)
	if string(before) != string(after) {
		t.Error("state rewritten within one second")
	}
}

func TestCPUPercentResetsThenRecovers(t *testing.T) {
	cases := []struct {
		name string
		at   time.Duration
		cur  CPUTimes
	}{
		{"stale", 31 * time.Second, CPUTimes{1600, 1200}},
		{"reboot", 5 * time.Second, CPUTimes{50, 40}},
		{"clock backwards", -time.Hour, CPUTimes{1100, 875}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := statePath(t)
			expect(t, p, 0, CPUTimes{1000, 800}, 0, false)
			expect(t, p, c.at, c.cur, 0, false)
			expect(t, p, c.at+5*time.Second, CPUTimes{c.cur.Total + 100, c.cur.Idle + 50}, 50, true)
		})
	}
}

func TestCPUPercentCorruptState(t *testing.T) {
	p := statePath(t)
	expect(t, p, 0, CPUTimes{1000, 800}, 0, false)
	if err := os.WriteFile(p, []byte("{oops"), 0o600); err != nil {
		t.Fatal(err)
	}
	expect(t, p, 5*time.Second, CPUTimes{1100, 875}, 0, false)
	expect(t, p, 10*time.Second, CPUTimes{1200, 950}, 25, true)
}

func TestCPUPercentClampsIdleDecrease(t *testing.T) {
	p := statePath(t)
	expect(t, p, 0, CPUTimes{1000, 800}, 0, false)
	expect(t, p, 5*time.Second, CPUTimes{1100, 799}, 100, true)
}

func TestCPUPercentUnwritable(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	expect(t, filepath.Join(file, "sub", "cpu.json"), 0, CPUTimes{1000, 800}, 0, false)
}

// macOS serves cached counters for up to a second when they are read often.
func TestCPUPercentUnchangedCountersRepeatLastValue(t *testing.T) {
	p := statePath(t)
	expect(t, p, 0, CPUTimes{1000, 800}, 0, false)
	expect(t, p, 5*time.Second, CPUTimes{1100, 875}, 25, true)
	expect(t, p, 6500*time.Millisecond, CPUTimes{1100, 875}, 25, true)
	expect(t, p, 10*time.Second, CPUTimes{1200, 925}, 50, true)
}
