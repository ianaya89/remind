package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// dataRoot is the resolved storage directory, set once at startup by config.
var dataRoot string

func rootDir() string {
	if dataRoot == "" {
		dataRoot = defaultDataDir()
	}
	return dataRoot
}

func storePath() string {
	return filepath.Join(rootDir(), "reminders.json")
}

// loadReminders reads the store, returning an empty slice if it doesn't exist.
func loadReminders() ([]Reminder, error) {
	b, err := os.ReadFile(storePath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var rs []Reminder
	if len(b) == 0 {
		return nil, nil
	}
	if err := json.Unmarshal(b, &rs); err != nil {
		return nil, err
	}
	return rs, nil
}

// saveReminders writes the store atomically (temp file + rename) so a crash
// mid-write can't corrupt the JSON.
func saveReminders(rs []Reminder) error {
	dir := rootDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(rs, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".remind-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, storePath())
}

// nextID returns the smallest unused positive ID.
func nextID(rs []Reminder) int {
	max := 0
	for _, r := range rs {
		if r.ID > max {
			max = r.ID
		}
	}
	return max + 1
}

func addReminder(r Reminder) (Reminder, error) {
	rs, err := loadReminders()
	if err != nil {
		return Reminder{}, err
	}
	r.ID = nextID(rs)
	rs = append(rs, r)
	if err := saveReminders(rs); err != nil {
		return Reminder{}, err
	}
	return r, nil
}

func removeReminder(id int) (bool, error) {
	rs, err := loadReminders()
	if err != nil {
		return false, err
	}
	out := rs[:0]
	found := false
	for _, r := range rs {
		if r.ID == id {
			found = true
			continue
		}
		out = append(out, r)
	}
	if !found {
		return false, nil
	}
	return true, saveReminders(out)
}

func markDone(id int) (bool, error) {
	return updateReminder(id, func(r *Reminder) { r.Done = true })
}

// updateReminder applies fn to the reminder with the given id and saves.
func updateReminder(id int, fn func(*Reminder)) (bool, error) {
	rs, err := loadReminders()
	if err != nil {
		return false, err
	}
	found := false
	for i := range rs {
		if rs[i].ID == id {
			fn(&rs[i])
			found = true
			break
		}
	}
	if !found {
		return false, nil
	}
	return true, saveReminders(rs)
}

func lastCheckPath() string {
	return filepath.Join(rootDir(), "lastcheck")
}

func writeLastCheck(t time.Time) {
	_ = os.WriteFile(lastCheckPath(), []byte(t.Format(time.RFC3339)), 0o644)
}

// readLastCheck returns the time the scheduler last ran `remind check`.
func readLastCheck() (time.Time, bool) {
	b, err := os.ReadFile(lastCheckPath())
	if err != nil {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, string(b))
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}
