// Package render formats usage as one status line.
package render

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/shougao/claude-sysbar/internal/metrics"
	"github.com/shougao/claude-sysbar/internal/session"
)

const separator = " · "

const (
	green  = "32"
	yellow = "33"
	red    = "31"
)

// item is a label and a percentage, which is empty if unavailable.
type item struct{ before, percent, color string }

func (i item) width() int {
	return utf8.RuneCountInString(i.before + i.percent)
}

func (i item) text(color bool) string {
	if !color || i.percent == "" {
		return i.before + i.percent
	}
	return i.before + "\x1b[" + i.color + "m" + i.percent + "\x1b[0m"
}

// Line formats the system usage and what is left of the Claude limits, coloring the percentages when color is set. Items
// that do not fit in width columns are left out; 0 means no limit.
func Line(s metrics.Snapshot, u session.Usage, width int, color bool) string {
	items := []item{cpu(s.CPU), usage("mem", s.Mem), usage("disk", s.Disk)}
	for _, l := range []struct {
		label string
		left  *int
	}{{"5h", u.FiveHour}, {"7d", u.SevenDay}, {"ctx", u.Context}} {
		if l.left != nil {
			items = append(items, left(l.label, *l.left))
		}
	}

	var shown []string
	used := 0
	for _, i := range items {
		need := i.width()
		if len(shown) > 0 {
			need += utf8.RuneCountInString(separator)
		}
		if width > 0 && used+need > width {
			continue
		}
		used += need
		shown = append(shown, i.text(color))
	}
	return strings.Join(shown, separator)
}

func cpu(p *float64) item {
	if p == nil {
		return item{before: "cpu --"}
	}
	return used("cpu ", *p)
}

func usage(label string, u *metrics.Usage) item {
	if u == nil || u.Total == 0 {
		return item{before: label + " --"}
	}
	return used(fmt.Sprintf("%s %s/%sg ", label, gib(u.Used), gib(u.Total)), 100*float64(u.Used)/float64(u.Total))
}

func used(before string, v float64) item {
	n := int(math.Round(v))
	color := green
	if n >= 90 {
		color = red
	} else if n >= 70 {
		color = yellow
	}
	return item{before: before, percent: strconv.Itoa(n) + "%", color: color}
}

func left(label string, n int) item {
	color := green
	if n <= 10 {
		color = red
	} else if n <= 30 {
		color = yellow
	}
	return item{before: label + " ", percent: strconv.Itoa(n) + "%", color: color}
}

func gib(b uint64) string {
	v := float64(b) / (1 << 30)
	if v >= 9.95 {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return strings.TrimSuffix(strconv.FormatFloat(v, 'f', 1, 64), ".0")
}
