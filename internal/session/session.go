// Package session reads the usage limits that Claude Code passes to the status
// line command.
package session

import (
	"math"
	"time"

	"github.com/tidwall/gjson"
)

// Quota is what remains of a limit.
type Quota struct {
	Left     int       // percent, rounded down
	ResetsAt time.Time // zero if unknown
}

// Usage holds the limits of a session; a nil field does not apply or is not
// known yet.
type Usage struct{ FiveHour, SevenDay, Context *Quota }

// Parse reads the session JSON, ignoring anything missing or malformed.
func Parse(data []byte, now time.Time) Usage {
	if !gjson.ValidBytes(data) {
		return Usage{}
	}
	return Usage{
		FiveHour: quota(gjson.GetBytes(data, "rate_limits.five_hour"), now),
		SevenDay: quota(gjson.GetBytes(data, "rate_limits.seven_day"), now),
		Context:  quota(gjson.GetBytes(data, "context_window"), now),
	}
}

func quota(v gjson.Result, now time.Time) *Quota {
	used := v.Get("used_percentage")
	if used.Type != gjson.Number {
		return nil
	}
	q := &Quota{Left: int(math.Floor(100 - min(max(used.Num, 0), 100)))}
	if resets := v.Get("resets_at"); resets.Type == gjson.Number {
		q.ResetsAt = time.Unix(resets.Int(), 0)
		if !q.ResetsAt.After(now) {
			return nil // the figure is from the previous window
		}
	}
	return q
}
