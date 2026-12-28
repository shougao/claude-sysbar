package session

import (
	"testing"
	"time"
)

var now = time.Unix(1_800_000_000, 0)

func TestParse(t *testing.T) {
	u := Parse([]byte(`{"rate_limits":{
		"five_hour":{"used_percentage":23.5,"resets_at":1800008000},
		"seven_day":{"used_percentage":41,"resets_at":1800273600}},
		"context_window":{"used_percentage":8}}`), now)
	if u.FiveHour == nil || u.FiveHour.Left != 76 || u.FiveHour.ResetsAt.Unix() != 1800008000 {
		t.Errorf("five hour: %+v", u.FiveHour)
	}
	if u.SevenDay == nil || u.SevenDay.Left != 59 {
		t.Errorf("seven day: %+v", u.SevenDay)
	}
	if u.Context == nil || u.Context.Left != 92 || !u.Context.ResetsAt.IsZero() {
		t.Errorf("context: %+v", u.Context)
	}
}

func TestParseHidesWhatIsUnavailable(t *testing.T) {
	for _, in := range []string{
		``, `not json`, `[]`, `{}`, `{"rate_limits":null,"context_window":{"used_percentage":null}}`,
		`{"rate_limits":{"five_hour":{"resets_at":1800008000}}}`,
		`{"rate_limits":{"five_hour":{"used_percentage":"23"}}}`,
		`{"rate_limits":{"five_hour":{"used_percentage":23,"resets_at":1800000000}}}`,
	} {
		if u := Parse([]byte(in), now); u != (Usage{}) {
			t.Errorf("%q: got %+v", in, u)
		}
	}
}

func TestParseWithoutFiveHourLimit(t *testing.T) {
	u := Parse([]byte(`{"rate_limits":{"seven_day":{"used_percentage":41,"resets_at":1800273600}}}`), now)
	if u.FiveHour != nil || u.SevenDay == nil {
		t.Errorf("got %+v", u)
	}
}

func TestParseClamps(t *testing.T) {
	for in, want := range map[string]int{"120": 0, "-5": 100, "99.6": 0, "100": 0, "0": 100} {
		u := Parse([]byte(`{"context_window":{"used_percentage":`+in+`}}`), now)
		if u.Context == nil || u.Context.Left != want {
			t.Errorf("%s: got %+v, want %d", in, u.Context, want)
		}
	}
}
