// Package metrics samples CPU, memory and disk usage.
package metrics

import (
	"os"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

// Usage is an amount in bytes.
type Usage struct{ Used, Total uint64 }

// Snapshot holds one sample; a nil field is unavailable.
type Snapshot struct {
	CPU       *float64
	Mem, Disk *Usage
}

// Collect samples everything it can.
func Collect(statePath string, now time.Time) Snapshot {
	var s Snapshot
	if t, err := cpu.Times(false); err == nil && len(t) > 0 {
		if p, ok := CPUPercent(statePath, now, sumTimes(runtime.GOOS, t[0])); ok {
			s.CPU = &p
		}
	}
	if m, err := mem.VirtualMemory(); err == nil && m.Total > 0 {
		s.Mem = &Usage{Used: m.Used, Total: m.Total}
	}
	if home, err := os.UserHomeDir(); err == nil {
		if d, err := disk.Usage(home); err == nil && d.Total > 0 && d.Free <= d.Total {
			// Not d.Used: on APFS it omits the other volumes sharing the disk.
			s.Disk = &Usage{Used: d.Total - d.Free, Total: d.Total}
		}
	}
	return s
}
