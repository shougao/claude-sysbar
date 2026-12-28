package metrics

import (
	"testing"
	"time"
)

func TestCollectReadsThisMachine(t *testing.T) {
	p := statePath(t)
	now := time.Now()
	if s := Collect(p, now); s.CPU != nil {
		t.Error("first run should have no CPU value")
	}
	// macOS may serve cached counters for about a second.
	var s Snapshot
	for i := 0; i < 30 && s.CPU == nil; i++ {
		time.Sleep(100 * time.Millisecond)
		s = Collect(p, now.Add(5*time.Second))
	}
	if s.CPU == nil || *s.CPU < 0 || *s.CPU > 100 {
		t.Errorf("CPU = %v", s.CPU)
	}
	for name, u := range map[string]*Usage{"mem": s.Mem, "disk": s.Disk} {
		if u == nil || u.Total == 0 || u.Used == 0 || u.Used > u.Total {
			t.Errorf("%s = %+v", name, u)
		}
	}
}
