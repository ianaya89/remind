package main

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

var errBadTime = errors.New("could not parse time")

// parseWhen turns a human time expression into an absolute time.
// Supported: "in 30m", "in 1h30m", "in 2d", "today 15:00", "tomorrow 9am",
// bare clock "15:00" / "9am" (today, or tomorrow if already past),
// "2006-01-02 15:04", "Mon 15:04" weekday names.
func parseWhen(s string, now time.Time) (time.Time, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return time.Time{}, errBadTime
	}

	if rest, ok := strings.CutPrefix(s, "in "); ok {
		d, err := parseDur(rest)
		if err != nil {
			return time.Time{}, err
		}
		return now.Add(d).Truncate(time.Minute), nil
	}

	if rest, ok := strings.CutPrefix(s, "tomorrow"); ok {
		return dayAt(now.AddDate(0, 0, 1), strings.TrimSpace(rest))
	}
	if rest, ok := strings.CutPrefix(s, "today"); ok {
		return dayAt(now, strings.TrimSpace(rest))
	}

	// weekday: "mon", "monday", optionally followed by a clock
	if t, ok := parseWeekday(s, now); ok {
		return t, nil
	}

	// absolute date layouts
	for _, l := range []string{"2006-01-02 15:04", "2006-01-02 3:04pm", "2006-01-02", "01-02 15:04", "02 jan 15:04"} {
		if t, err := time.ParseInLocation(l, s, now.Location()); err == nil {
			if t.Year() == 0 {
				t = t.AddDate(now.Year(), 0, 0)
			}
			return t, nil
		}
	}

	// bare clock -> next occurrence
	if hh, mm, ok := parseHM(s); ok {
		t := time.Date(now.Year(), now.Month(), now.Day(), hh, mm, 0, 0, now.Location())
		if !t.After(now) {
			t = t.AddDate(0, 0, 1)
		}
		return t, nil
	}

	return time.Time{}, errBadTime
}

// dayAt returns the given day at clock (default 09:00 if clock empty).
func dayAt(day time.Time, clock string) (time.Time, error) {
	hh, mm := 9, 0
	if clock != "" {
		var ok bool
		hh, mm, ok = parseHM(clock)
		if !ok {
			return time.Time{}, errBadTime
		}
	}
	return time.Date(day.Year(), day.Month(), day.Day(), hh, mm, 0, 0, day.Location()), nil
}

var weekdays = map[string]time.Weekday{
	"sun": time.Sunday, "sunday": time.Sunday,
	"mon": time.Monday, "monday": time.Monday,
	"tue": time.Tuesday, "tuesday": time.Tuesday,
	"wed": time.Wednesday, "wednesday": time.Wednesday,
	"thu": time.Thursday, "thursday": time.Thursday,
	"fri": time.Friday, "friday": time.Friday,
	"sat": time.Saturday, "saturday": time.Saturday,
}

func parseWeekday(s string, now time.Time) (time.Time, bool) {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return time.Time{}, false
	}
	wd, ok := weekdays[fields[0]]
	if !ok {
		return time.Time{}, false
	}
	hh, mm := 9, 0
	if len(fields) > 1 {
		if h, m, ok := parseHM(strings.Join(fields[1:], " ")); ok {
			hh, mm = h, m
		} else {
			return time.Time{}, false
		}
	}
	day := now
	for i := 0; i < 8; i++ {
		if day.Weekday() == wd {
			cand := time.Date(day.Year(), day.Month(), day.Day(), hh, mm, 0, 0, now.Location())
			if cand.After(now) {
				return cand, true
			}
		}
		day = day.AddDate(0, 0, 1)
	}
	return time.Time{}, false
}

// parseDur extends time.ParseDuration with a day suffix ("2d", "1d6h").
func parseDur(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, 'd'); i >= 0 {
		days, err := strconv.Atoi(s[:i])
		if err != nil {
			return 0, errBadTime
		}
		d := time.Duration(days) * 24 * time.Hour
		rest := strings.TrimSpace(s[i+1:])
		if rest == "" {
			return d, nil
		}
		extra, err := time.ParseDuration(rest)
		if err != nil {
			return 0, errBadTime
		}
		return d + extra, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, errBadTime
	}
	return d, nil
}

func parseHM(s string) (int, int, bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	for _, l := range []string{"15:04", "3:04pm", "3pm", "3 pm", "15"} {
		if t, err := time.Parse(l, s); err == nil {
			return t.Hour(), t.Minute(), true
		}
	}
	return 0, 0, false
}
