// Package render formats usage as one status line.
package render

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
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

// item is a label, a percentage and the text after it.
type item struct{ before, percent, after, color string }

func (i item) width() int {
	return utf8.RuneCountInString(i.before + i.percent + i.after)
}

func (i item) text(color bool) string {
	if !color || i.percent == "" {
		return i.before + i.percent + i.after
	}
	return i.before + "\x1b[" + i.color + "m" + i.percent + "\x1b[0m" + i.after
}

// Line formats the usage, coloring the percentages when color is set. Items
// that do not fit in width columns are left out; 0 means no limit.
func Line(s metrics.Snapshot, u session.Usage, now time.Time, width int, color bool) string {
	items := []item{cpu(s.CPU), usage("mem", s.Mem), usage("disk", s.Disk)}
	for _, l := range []struct {
		label string
		quota *session.Quota
	}{{"5h", u.FiveHour}, {"7d", u.SevenDay}, {"ctx", u.Context}} {
		if l.quota != nil {
			items = append(items, left(l.label, *l.quota, now))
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

func left(label string, q session.Quota, now time.Time) item {
	color := green
	if q.Left <= 10 {
		color = red
	} else if q.Left <= 30 {
		color = yellow
	}
	after := " left"
	if !q.ResetsAt.IsZero() {
		after += " (" + duration(q.ResetsAt.Sub(now)) + ")"
	}
	return item{before: label + " ", percent: strconv.Itoa(q.Left) + "%", after: after, color: color}
}

func duration(d time.Duration) string {
	m := int(d.Minutes())
	switch {
	case m >= 24*60:
		return fmt.Sprintf("%dd%dh", m/(24*60), m/60%24)
	case m >= 60:
		return fmt.Sprintf("%dh%dm", m/60, m%60)
	case m >= 1:
		return fmt.Sprintf("%dm", m)
	}
	return "<1m"
}

func gib(b uint64) string {
	v := float64(b) / (1 << 30)
	if v >= 9.95 {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return strings.TrimSuffix(strconv.FormatFloat(v, 'f', 1, 64), ".0")
}
