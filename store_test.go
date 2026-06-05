package main

import (
	"testing"
	"time"
)

func TestStoreRoundtrip(t *testing.T) {
	dataRoot = t.TempDir()

	rs, err := loadReminders()
	if err != nil || len(rs) != 0 {
		t.Fatalf("empty store: rs=%v err=%v", rs, err)
	}

	a, err := addReminder(Reminder{Message: "one", Due: time.Now(), CreatedAt: time.Now()})
	if err != nil || a.ID != 1 {
		t.Fatalf("add one: id=%d err=%v", a.ID, err)
	}
	b, err := addReminder(Reminder{Message: "two", Due: time.Now(), CreatedAt: time.Now()})
	if err != nil || b.ID != 2 {
		t.Fatalf("add two: id=%d err=%v", b.ID, err)
	}

	if rs, _ = loadReminders(); len(rs) != 2 {
		t.Fatalf("want 2 reminders, got %d", len(rs))
	}

	if ok, _ := markDone(1); !ok {
		t.Fatal("markDone(1) not found")
	}
	rs, _ = loadReminders()
	for _, r := range rs {
		if r.ID == 1 && !r.Done {
			t.Error("reminder 1 should be done")
		}
	}

	if ok, _ := removeReminder(2); !ok {
		t.Fatal("removeReminder(2) not found")
	}
	if rs, _ = loadReminders(); len(rs) != 1 {
		t.Fatalf("after rm want 1, got %d", len(rs))
	}

	// ID after removal keeps climbing off the max present
	c, _ := addReminder(Reminder{Message: "three", Due: time.Now(), CreatedAt: time.Now()})
	if c.ID != 2 {
		t.Errorf("nextID after rm: want 2, got %d", c.ID)
	}

	if ok, _ := removeReminder(999); ok {
		t.Error("removeReminder(999) should report not found")
	}
}

func TestSortReminders(t *testing.T) {
	now := time.Now()
	rs := []Reminder{
		{ID: 1, Due: now.Add(2 * time.Hour)},
		{ID: 2, Due: now.Add(1 * time.Hour), Done: true},
		{ID: 3, Due: now.Add(30 * time.Minute)},
	}
	sortReminders(rs)
	// pending soonest first (3 then 1), done last (2)
	if rs[0].ID != 3 || rs[1].ID != 1 || rs[2].ID != 2 {
		t.Errorf("order = %d,%d,%d", rs[0].ID, rs[1].ID, rs[2].ID)
	}
}
