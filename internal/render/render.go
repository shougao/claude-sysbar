// Package render formats a sample as one status line.
package render

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/shougao/claude-sysbar/internal/metrics"
)

// Line formats s, coloring the percentages when color is set.
func Line(s metrics.Snapshot, color bool) string {
	cpu := "CPU --"
	if s.CPU != nil {
		cpu = "CPU " + percent(*s.CPU, color)
	}
	return strings.Join([]string{cpu, usage("MEM", s.Mem, color), usage("DISK", s.Disk, color)}, " │ ")
}

func usage(label string, u *metrics.Usage, color bool) string {
	if u == nil || u.Total == 0 {
		return label + " --"
	}
	p := 100 * float64(u.Used) / float64(u.Total)
	return fmt.Sprintf("%s %s/%sG %s", label, gib(u.Used), gib(u.Total), percent(p, color))
}

func gib(b uint64) string {
	v := float64(b) / (1 << 30)
	if v >= 100 {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return strings.TrimSuffix(strconv.FormatFloat(v, 'f', 1, 64), ".0")
}

func percent(v float64, color bool) string {
	n := int(math.Round(v))
	text := strconv.Itoa(n) + "%"
	if !color {
		return text
	}
	code := "32" // green
	if n >= 90 {
		code = "31" // red
	} else if n >= 70 {
		code = "33" // yellow
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}
