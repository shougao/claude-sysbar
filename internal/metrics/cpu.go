package metrics

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"

	"github.com/shougao/claude-sysbar/internal/atomicfile"
)

const (
	minInterval = time.Second
	maxInterval = 30 * time.Second
)

// CPUTimes holds cumulative CPU seconds since boot.
type CPUTimes struct{ Total, Idle float64 }

type cpuState struct {
	Time    time.Time `json:"time"`
	Total   float64   `json:"total"`
	Idle    float64   `json:"idle"`
	Percent *float64  `json:"percent,omitempty"`
}

// sumTimes adds up the counters without gopsutil's Total, which counts some
// time twice: Linux includes guest time in user, Windows includes interrupt
// time in system.
func sumTimes(goos string, t cpu.TimesStat) CPUTimes {
	idle := t.Idle + t.Iowait
	total := idle + t.User + t.System + t.Nice + t.Softirq + t.Steal
	if goos != "windows" {
		total += t.Irq
	}
	return CPUTimes{Total: total, Idle: idle}
}

// CPUPercent returns the average usage since the sample stored at statePath and
// stores cur for the next run. It reports false when there is no usable
// earlier sample.
func CPUPercent(statePath string, now time.Time, cur CPUTimes) (float64, bool) {
	next := cpuState{Time: now, Total: cur.Total, Idle: cur.Idle}
	if prev, ok := loadState(statePath); ok {
		elapsed := now.Sub(prev.Time)
		tooSoon := elapsed < minInterval
		// macOS serves cached counters for a while when they are read often.
		cached := elapsed <= maxInterval && cur.Total == prev.Total
		if elapsed >= 0 && (tooSoon || cached) {
			if prev.Percent == nil {
				return 0, false
			}
			return *prev.Percent, true
		}
		if total := cur.Total - prev.Total; elapsed > 0 && elapsed <= maxInterval && total > 0 {
			p := 100 * (1 - (cur.Idle-prev.Idle)/total)
			p = min(max(p, 0), 100)
			next.Percent = &p
		}
	}
	saveState(statePath, next)
	if next.Percent == nil {
		return 0, false
	}
	return *next.Percent, true
}

func loadState(path string) (cpuState, bool) {
	var s cpuState
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &s) != nil {
		return cpuState{}, false
	}
	return s, true
}

// saveState is best effort: without it only the CPU value is unavailable.
func saveState(path string, s cpuState) {
	b, err := json.Marshal(s)
	if err != nil || os.MkdirAll(filepath.Dir(path), 0o700) != nil {
		return
	}
	_ = atomicfile.Write(path, b, 0o600)
}
