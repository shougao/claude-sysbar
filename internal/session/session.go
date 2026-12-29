// Package session reads the usage limits that Claude Code passes to the status
// line command.
package session

import (
	"math"
	"time"

	"github.com/tidwall/gjson"
)

// Usage holds the percentage left of each limit, rounded down; a nil field does
// not apply or is not known yet.
type Usage struct{ FiveHour, SevenDay, Context *int }

// Parse reads the session JSON, ignoring anything missing or malformed.
func Parse(data []byte, now time.Time) Usage {
	if !gjson.ValidBytes(data) {
		return Usage{}
	}
	return Usage{
		FiveHour: left(gjson.GetBytes(data, "rate_limits.five_hour"), now),
		SevenDay: left(gjson.GetBytes(data, "rate_limits.seven_day"), now),
		Context:  left(gjson.GetBytes(data, "context_window"), now),
	}
}

func left(v gjson.Result, now time.Time) *int {
	used := v.Get("used_percentage")
	if used.Type != gjson.Number {
		return nil
	}
	if resets := v.Get("resets_at"); resets.Type == gjson.Number && resets.Int() <= now.Unix() {
		return nil // the figure is from the previous window
	}
	n := int(math.Floor(100 - min(max(used.Num, 0), 100)))
	return &n
}
