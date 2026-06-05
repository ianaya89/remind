package main

import (
	"testing"
	"time"
)

func TestCanonicalRepeat(t *testing.T) {
	tests := map[string]string{
		"":             "",
		"none":         "",
		"daily":        "daily",
		"weekdays":     "weekdays",
		"2w":           "every 2w",
		"every 2w":     "every 2w",
		"every 3 days": "every 3d",
		"every 6h":     "every 6h",
		"annually":     "yearly",
		"monthly":      "monthly",
		"mon,wed,fri":  "mon,wed,fri",
		"fri+mon":      "mon,fri", // sorted by weekday order
		"sat sun":      "sun,sat",
		"every week":   "weekly",
		"every 1d":     "daily",
	}
	for in, want := range tests {
		got, err := canonicalRepeat(in)
		if err != nil {
			t.Errorf("canonicalRepeat(%q): %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("canonicalRepeat(%q) = %q, want %q", in, got, want)
		}
	}
	for _, bad := range []string{"bogus", "every", "every 0d", "every 2x", "monday,bogus"} {
		if _, err := canonicalRepeat(bad); err == nil {
			t.Errorf("canonicalRepeat(%q): expected error", bad)
		}
	}
}

func TestNextOccurIntervals(t *testing.T) {
	base := time.Date(2026, 6, 5, 9, 0, 0, 0, time.Local) // Friday
	cases := []struct {
		repeat string
		want   time.Time
	}{
		{"every 6h", base.Add(6 * time.Hour)},
		{"every 3d", base.AddDate(0, 0, 3)},
		{"every 2w", base.AddDate(0, 0, 14)},
		{"weekly", base.AddDate(0, 0, 7)},
		{"monthly", base.AddDate(0, 1, 0)},
		{"yearly", base.AddDate(1, 0, 0)},
		{"every 2mo", base.AddDate(0, 2, 0)},
	}
	for _, c := range cases {
		if got := nextOccur(base, c.repeat); !got.Equal(c.want) {
			t.Errorf("nextOccur(%q) = %v, want %v", c.repeat, got, c.want)
		}
	}
}

func TestNextOccurWeekdaySet(t *testing.T) {
	// mon,wed,fri starting from Friday -> Monday -> Wednesday -> Friday
	fri := time.Date(2026, 6, 5, 9, 0, 0, 0, time.Local)
	mon := nextOccur(fri, "mon,wed,fri")
	if mon.Weekday() != time.Monday {
		t.Fatalf("from Fri: got %v (%v)", mon, mon.Weekday())
	}
	wed := nextOccur(mon, "mon,wed,fri")
	if wed.Weekday() != time.Wednesday {
		t.Fatalf("from Mon: got %v (%v)", wed, wed.Weekday())
	}
	// clock-of-day is preserved
	if mon.Hour() != 9 || mon.Minute() != 0 {
		t.Errorf("clock not preserved: %v", mon)
	}
}

func TestNextOccurMonthlyEndOfMonth(t *testing.T) {
	// Jan 31 + monthly: Go normalizes Feb 31 -> Mar 3 (2026 non-leap).
	jan31 := time.Date(2026, 1, 31, 8, 0, 0, 0, time.Local)
	got := nextOccur(jan31, "monthly")
	want := time.Date(2026, 3, 3, 8, 0, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Errorf("monthly from Jan 31 = %v, want %v", got, want)
	}
}
