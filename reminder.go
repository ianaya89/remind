package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// repeat kinds. Empty string means one-shot. These are canonical aliases;
// arbitrary intervals ("every 2w") and weekday sets ("mon,wed,fri") are also
// accepted — see parseRepeat.
const (
	repeatNone     = ""
	repeatHourly   = "hourly"
	repeatDaily    = "daily"
	repeatWeekly   = "weekly"
	repeatMonthly  = "monthly"
	repeatYearly   = "yearly"
	repeatWeekdays = "weekdays"
)

// repeatCycle is the preset list the TUI's `r` key cycles through. Custom
// intervals/weekday-sets are reachable via the CLI's --repeat.
var repeatCycle = []string{
	repeatNone, repeatDaily, repeatWeekdays, repeatWeekly,
	"every 2w", repeatMonthly, repeatYearly,
}

// recur is a parsed repeat spec: either a fixed interval (n × unit) or a set of
// weekdays to fire on.
type recur struct {
	none bool
	n    int            // interval count
	unit string         // m, h, d, w, mo, y
	days []time.Weekday // non-empty for a weekday set
}

var unitAliases = map[string]string{
	"m": "m", "min": "m", "mins": "m", "minute": "m", "minutes": "m",
	"h": "h", "hr": "h", "hrs": "h", "hour": "h", "hours": "h",
	"d": "d", "day": "d", "days": "d",
	"w": "w", "wk": "w", "wks": "w", "week": "w", "weeks": "w",
	"mo": "mo", "month": "mo", "months": "mo",
	"y": "y", "yr": "y", "yrs": "y", "year": "y", "years": "y",
}

// parseRepeat accepts: "" / "none"; aliases hourly/daily/weekly/monthly/yearly/
// weekdays; intervals "every 2w" / "2w" / "every 3 days"; and weekday sets
// "mon,wed,fri" / "mon+fri".
func parseRepeat(s string) (recur, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case repeatNone, "none":
		return recur{none: true}, nil
	case repeatHourly:
		return recur{n: 1, unit: "h"}, nil
	case repeatDaily:
		return recur{n: 1, unit: "d"}, nil
	case repeatWeekly:
		return recur{n: 1, unit: "w"}, nil
	case repeatMonthly:
		return recur{n: 1, unit: "mo"}, nil
	case repeatYearly, "annually":
		return recur{n: 1, unit: "y"}, nil
	case repeatWeekdays:
		return recur{days: []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}}, nil
	}
	s = strings.TrimSpace(strings.TrimPrefix(s, "every "))
	if r, ok := tryInterval(s); ok {
		return r, nil
	}
	if days, ok := parseWeekdaySet(s); ok {
		return recur{days: days}, nil
	}
	return recur{}, fmt.Errorf("invalid repeat (try: daily, weekdays, every 2w, monthly, mon,wed,fri)")
}

// tryInterval parses "2w", "3 days", or a bare unit "week" (count defaults 1).
func tryInterval(s string) (recur, bool) {
	s = strings.TrimSpace(s)
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	n := 1
	if i > 0 {
		v, err := strconv.Atoi(s[:i])
		if err != nil || v < 1 {
			return recur{}, false
		}
		n = v
	}
	u, ok := unitAliases[strings.TrimSpace(s[i:])]
	if !ok {
		return recur{}, false
	}
	return recur{n: n, unit: u}, true
}

// parseWeekdaySet parses "mon,wed,fri" / "mon+fri" / "mon fri" into a sorted,
// deduped weekday slice. weekdays map is defined in timeparse.go.
func parseWeekdaySet(s string) ([]time.Weekday, bool) {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == '+' || r == ' ' || r == '/'
	})
	if len(fields) == 0 {
		return nil, false
	}
	seen := map[time.Weekday]bool{}
	for _, f := range fields {
		wd, ok := weekdays[f]
		if !ok {
			return nil, false
		}
		seen[wd] = true
	}
	var out []time.Weekday
	for wd := time.Sunday; wd <= time.Saturday; wd++ {
		if seen[wd] {
			out = append(out, wd)
		}
	}
	return out, true
}

// String renders a recur back to its canonical stored form.
func (r recur) String() string {
	if r.none {
		return repeatNone
	}
	if len(r.days) > 0 {
		if isMonFri(r.days) {
			return repeatWeekdays
		}
		names := make([]string, len(r.days))
		for i, wd := range r.days {
			names[i] = strings.ToLower(wd.String()[:3])
		}
		return strings.Join(names, ",")
	}
	if r.n == 1 {
		switch r.unit {
		case "h":
			return repeatHourly
		case "d":
			return repeatDaily
		case "w":
			return repeatWeekly
		case "mo":
			return repeatMonthly
		case "y":
			return repeatYearly
		}
	}
	return fmt.Sprintf("every %d%s", r.n, r.unit)
}

func isMonFri(days []time.Weekday) bool {
	if len(days) != 5 {
		return false
	}
	for i, wd := range []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday} {
		if days[i] != wd {
			return false
		}
	}
	return true
}

// canonicalRepeat validates a user repeat string and returns its stored form.
func canonicalRepeat(s string) (string, error) {
	r, err := parseRepeat(s)
	if err != nil {
		return "", err
	}
	return r.String(), nil
}

func validRepeat(r string) bool {
	_, err := parseRepeat(r)
	return err == nil
}

// nextRepeat returns the next preset when cycling repeat in the TUI.
func nextRepeat(r string) string {
	for i, v := range repeatCycle {
		if v == r {
			return repeatCycle[(i+1)%len(repeatCycle)]
		}
	}
	return repeatCycle[0]
}

type Reminder struct {
	ID        int       `json:"id"`
	Message   string    `json:"message"`
	Due       time.Time `json:"due"`
	Repeat    string    `json:"repeat,omitempty"`
	Done      bool      `json:"done,omitempty"`
	Disabled  bool      `json:"disabled,omitempty"` // paused: kept on record, never fires
	CreatedAt time.Time `json:"created_at"`
	FiredAt   time.Time `json:"fired_at,omitempty"`
}

// nextOccur advances t by one period of repeat. Returns t unchanged for
// one-shot or an unparseable spec.
func nextOccur(t time.Time, repeat string) time.Time {
	r, err := parseRepeat(repeat)
	if err != nil || r.none {
		return t
	}
	if len(r.days) > 0 {
		set := map[time.Weekday]bool{}
		for _, wd := range r.days {
			set[wd] = true
		}
		n := t.AddDate(0, 0, 1)
		for i := 0; i < 14 && !set[n.Weekday()]; i++ {
			n = n.AddDate(0, 0, 1)
		}
		return n
	}
	switch r.unit {
	case "m":
		return t.Add(time.Duration(r.n) * time.Minute)
	case "h":
		return t.Add(time.Duration(r.n) * time.Hour)
	case "d":
		return t.AddDate(0, 0, r.n)
	case "w":
		return t.AddDate(0, 0, 7*r.n)
	case "mo":
		return t.AddDate(0, r.n, 0)
	case "y":
		return t.AddDate(r.n, 0, 0)
	}
	return t
}

// sortReminders orders active pending (soonest first), then paused, then done.
func sortReminders(rs []Reminder) {
	rank := func(r Reminder) int {
		switch {
		case r.Done:
			return 2
		case r.Disabled:
			return 1
		default:
			return 0
		}
	}
	sort.SliceStable(rs, func(i, j int) bool {
		if ri, rj := rank(rs[i]), rank(rs[j]); ri != rj {
			return ri < rj
		}
		return rs[i].Due.Before(rs[j].Due)
	})
}

// humanWhen renders a due time relative to now for list output.
func humanWhen(due, now time.Time) string {
	d := due.Sub(now)
	switch {
	case d < -time.Minute:
		return "overdue " + shortDur(-d)
	case d < time.Minute:
		return "now"
	case d < 24*time.Hour && due.Day() == now.Day():
		return "today " + due.Format("15:04")
	case d < 48*time.Hour && due.Day() == now.AddDate(0, 0, 1).Day():
		return "tomorrow " + due.Format("15:04")
	default:
		return due.Format("Mon 02 Jan 15:04")
	}
}

func shortDur(d time.Duration) string {
	if d >= 24*time.Hour {
		days := int(d.Hours()) / 24
		return itoa(days) + "d"
	}
	if d >= time.Hour {
		return itoa(int(d.Hours())) + "h"
	}
	m := int(d.Minutes())
	if m < 1 {
		m = 1
	}
	return itoa(m) + "m"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b strings.Builder
	var digits []byte
	for n > 0 {
		digits = append(digits, byte('0'+n%10))
		n /= 10
	}
	if neg {
		b.WriteByte('-')
	}
	for i := len(digits) - 1; i >= 0; i-- {
		b.WriteByte(digits[i])
	}
	return b.String()
}
