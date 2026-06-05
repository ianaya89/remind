package main

import (
	"testing"
	"time"
)

func TestParseWhen(t *testing.T) {
	// fixed reference: Fri 2026-06-05 10:00 local
	now := time.Date(2026, 6, 5, 10, 0, 0, 0, time.Local)

	tests := []struct {
		in   string
		want time.Time
	}{
		{"in 30m", now.Add(30 * time.Minute).Truncate(time.Minute)},
		{"in 2h", now.Add(2 * time.Hour).Truncate(time.Minute)},
		{"in 1h30m", now.Add(90 * time.Minute).Truncate(time.Minute)},
		{"in 2d", now.Add(48 * time.Hour).Truncate(time.Minute)},
		{"today 15:00", time.Date(2026, 6, 5, 15, 0, 0, 0, time.Local)},
		{"tomorrow 9am", time.Date(2026, 6, 6, 9, 0, 0, 0, time.Local)},
		{"tomorrow", time.Date(2026, 6, 6, 9, 0, 0, 0, time.Local)},
		{"15:00", time.Date(2026, 6, 5, 15, 0, 0, 0, time.Local)},
		{"9am", time.Date(2026, 6, 6, 9, 0, 0, 0, time.Local)}, // 9am already past -> tomorrow
		{"2026-06-10 14:30", time.Date(2026, 6, 10, 14, 30, 0, 0, time.Local)},
	}
	for _, tc := range tests {
		got, err := parseWhen(tc.in, now)
		if err != nil {
			t.Errorf("parseWhen(%q): unexpected error %v", tc.in, err)
			continue
		}
		if !got.Equal(tc.want) {
			t.Errorf("parseWhen(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestParseWhenWeekday(t *testing.T) {
	now := time.Date(2026, 6, 5, 10, 0, 0, 0, time.Local) // Friday
	got, err := parseWhen("mon 18:00", now)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 6, 8, 18, 0, 0, 0, time.Local) // next Monday
	if !got.Equal(want) {
		t.Errorf("parseWhen(mon 18:00) = %v, want %v", got, want)
	}
}

func TestParseWhenErrors(t *testing.T) {
	now := time.Now()
	for _, in := range []string{"", "flurb", "in xyz", "25:99"} {
		if _, err := parseWhen(in, now); err == nil {
			t.Errorf("parseWhen(%q): expected error", in)
		}
	}
}

func TestNextOccur(t *testing.T) {
	base := time.Date(2026, 6, 5, 9, 0, 0, 0, time.Local) // Friday
	if got := nextOccur(base, repeatDaily); !got.Equal(base.AddDate(0, 0, 1)) {
		t.Errorf("daily: %v", got)
	}
	if got := nextOccur(base, repeatWeekly); !got.Equal(base.AddDate(0, 0, 7)) {
		t.Errorf("weekly: %v", got)
	}
	// Friday + weekdays -> Monday (skip weekend)
	if got := nextOccur(base, repeatWeekdays); got.Weekday() != time.Monday {
		t.Errorf("weekdays from Friday: got %v (%v)", got, got.Weekday())
	}
	if got := nextOccur(base, repeatNone); !got.Equal(base) {
		t.Errorf("none should be unchanged: %v", got)
	}
}
