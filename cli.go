package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

var version = "dev"

var cfg config

func main() {
	cfg = loadConfig()
	dataRoot = cfg.dataDir

	args := os.Args[1:]
	if len(args) == 0 {
		runTUI()
		return
	}

	switch args[0] {
	case "add", "a":
		runAdd(args[1:])
	case "ls", "list", "l":
		runList()
	case "rm", "del", "delete":
		runRm(args[1:])
	case "done", "d":
		runDone(args[1:])
	case "snooze", "s":
		runSnooze(args[1:])
	case "edit", "e":
		runEdit(args[1:])
	case "disable", "pause":
		runPause(args[1:], true)
	case "enable", "resume":
		runPause(args[1:], false)
	case "status", "doctor":
		runStatus()
	case "check":
		runCheck()
	case "ntfy":
		runNtfy(args[1:])
	case "sinks":
		runSinks(args[1:])
	case "install":
		mustOK(installScheduler())
	case "uninstall":
		mustOK(uninstallScheduler())
	case "test":
		runTest(args[1:])
	case "-v", "--version", "version":
		fmt.Println("remind", version)
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", args[0])
		usage()
		os.Exit(2)
	}
}

func mustOK(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// runAdd: remind add "message" "when" [--repeat daily]
func runAdd(args []string) {
	var repeat string
	var rest []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--repeat", "-r":
			if i+1 >= len(args) {
				mustOK(fmt.Errorf("--repeat needs a value"))
			}
			repeat = strings.ToLower(args[i+1])
			i++
		default:
			rest = append(rest, args[i])
		}
	}
	if len(rest) < 2 {
		mustOK(fmt.Errorf(`usage: remind add "message" "when" [--repeat daily]`))
	}
	rep, err := canonicalRepeat(repeat)
	mustOK(err)
	msg := rest[0]
	when := strings.Join(rest[1:], " ")
	due, err := parseWhen(when, time.Now())
	mustOK(err)

	r, err := addReminder(Reminder{
		Message:   msg,
		Due:       due,
		Repeat:    rep,
		CreatedAt: time.Now(),
	})
	mustOK(err)
	fmt.Printf("#%d  %s  %s\n", r.ID, humanWhen(r.Due, time.Now()), r.Message)
}

func runList() {
	rs, err := loadReminders()
	mustOK(err)
	if len(rs) == 0 {
		fmt.Println("no reminders")
		return
	}
	sortReminders(rs)
	now := time.Now()
	for _, r := range rs {
		state := " "
		switch {
		case r.Done:
			state = "x"
		case r.Disabled:
			state = "~"
		}
		when := humanWhen(r.Due, now)
		if r.Disabled {
			when = "paused"
		}
		rep := ""
		if r.Repeat != "" {
			rep = "  ↻" + r.Repeat
		}
		fmt.Printf("[%s] #%-3d %-22s %s%s\n", state, r.ID, when, r.Message, rep)
	}
}

func runRm(args []string) {
	if len(args) == 0 {
		mustOK(fmt.Errorf("usage: remind rm <id>"))
	}
	id, ok := atoiSafe(args[0])
	if !ok {
		mustOK(fmt.Errorf("invalid id %q", args[0]))
	}
	found, err := removeReminder(id)
	mustOK(err)
	if !found {
		fmt.Fprintf(os.Stderr, "no reminder #%d\n", id)
		os.Exit(1)
	}
	fmt.Printf("removed #%d\n", id)
}

func runDone(args []string) {
	if len(args) == 0 {
		mustOK(fmt.Errorf("usage: remind done <id>"))
	}
	id, ok := atoiSafe(args[0])
	if !ok {
		mustOK(fmt.Errorf("invalid id %q", args[0]))
	}
	found, err := markDone(id)
	mustOK(err)
	if !found {
		fmt.Fprintf(os.Stderr, "no reminder #%d\n", id)
		os.Exit(1)
	}
	fmt.Printf("done #%d\n", id)
}

// argID parses the leading id argument or exits with a usage error.
func argID(args []string, usage string) int {
	if len(args) == 0 {
		mustOK(fmt.Errorf("%s", usage))
	}
	id, ok := atoiSafe(args[0])
	if !ok {
		mustOK(fmt.Errorf("invalid id %q", args[0]))
	}
	return id
}

func notFound(found bool, id int) {
	if !found {
		fmt.Fprintf(os.Stderr, "no reminder #%d\n", id)
		os.Exit(1)
	}
}

// runSnooze: remind snooze <id> <dur>  — push due to now+dur, un-done, un-pause.
func runSnooze(args []string) {
	id := argID(args, "usage: remind snooze <id> <dur>   e.g. remind snooze 3 10m")
	if len(args) < 2 {
		mustOK(fmt.Errorf("usage: remind snooze <id> <dur>   e.g. remind snooze 3 10m"))
	}
	d, err := parseDur(strings.Join(args[1:], " "))
	mustOK(err)
	due := time.Now().Add(d).Truncate(time.Minute)
	found, err := updateReminder(id, func(r *Reminder) {
		r.Due = due
		r.Done = false
		r.Disabled = false
	})
	mustOK(err)
	notFound(found, id)
	fmt.Printf("snoozed #%d → %s\n", id, humanWhen(due, time.Now()))
}

// runEdit: remind edit <id> [--msg X] [--when X] [--repeat X]
func runEdit(args []string) {
	id := argID(args, `usage: remind edit <id> [--msg "..."] [--when "..."] [--repeat ...]`)
	var newMsg, newWhen, newRepeat *string
	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		next := func() string {
			if i+1 >= len(rest) {
				mustOK(fmt.Errorf("%s needs a value", rest[i]))
			}
			i++
			return rest[i]
		}
		switch rest[i] {
		case "--msg", "-m":
			v := next()
			newMsg = &v
		case "--when", "-w":
			v := next()
			newWhen = &v
		case "--repeat", "-r":
			v := next()
			newRepeat = &v
		default:
			mustOK(fmt.Errorf("unknown flag %q", rest[i]))
		}
	}
	if newMsg == nil && newWhen == nil && newRepeat == nil {
		mustOK(fmt.Errorf("nothing to change (use --msg/--when/--repeat)"))
	}
	var due time.Time
	if newWhen != nil {
		d, err := parseWhen(*newWhen, time.Now())
		mustOK(err)
		due = d
	}
	var rep string
	if newRepeat != nil {
		r, err := canonicalRepeat(*newRepeat)
		mustOK(err)
		rep = r
	}
	found, err := updateReminder(id, func(r *Reminder) {
		if newMsg != nil {
			r.Message = *newMsg
		}
		if newWhen != nil {
			r.Due = due
		}
		if newRepeat != nil {
			r.Repeat = rep
		}
	})
	mustOK(err)
	notFound(found, id)
	fmt.Printf("edited #%d\n", id)
}

// runPause toggles the disabled (paused) flag: kept on record, never fires.
func runPause(args []string, disable bool) {
	verb := "disabled"
	if !disable {
		verb = "enabled"
	}
	id := argID(args, fmt.Sprintf("usage: remind %s <id>", map[bool]string{true: "disable", false: "enable"}[disable]))
	found, err := updateReminder(id, func(r *Reminder) { r.Disabled = disable })
	mustOK(err)
	notFound(found, id)
	fmt.Printf("%s #%d\n", verb, id)
}

// runCheck fires every due, not-done reminder. One-shots are marked done;
// recurring ones advance to their next occurrence. Invoked by the scheduler.
func runCheck() {
	rs, err := loadReminders()
	mustOK(err)
	now := time.Now()
	changed := false
	for i := range rs {
		r := &rs[i]
		if r.Done || r.Disabled || r.Due.After(now) {
			continue
		}
		if err := notify(cfg, *r); err != nil {
			fmt.Fprintf(os.Stderr, "notify #%d: %v\n", r.ID, err)
		}
		r.FiredAt = now
		if r.Repeat == repeatNone {
			r.Done = true
		} else {
			for !r.Due.After(now) {
				r.Due = nextOccur(r.Due, r.Repeat)
			}
		}
		changed = true
	}
	if changed {
		mustOK(saveReminders(rs))
	}
	writeLastCheck(now)
}

// runTest fires a sample notification through all sinks to verify config.
func runTest(args []string) {
	msg := "remind test notification"
	if len(args) > 0 {
		msg = strings.Join(args, " ")
	}
	if cfg.usesNtfy() && cfg.ntfyTopic == "" {
		fmt.Fprintln(os.Stderr, "warning: sinks include ntfy but no topic set — run: remind ntfy setup")
	}
	mustOK(notify(cfg, Reminder{Message: msg}))
	var active []string
	if cfg.usesLocal() {
		active = append(active, "local")
	}
	if cfg.usesNtfy() && cfg.ntfyTopic != "" {
		active = append(active, "ntfy:"+cfg.ntfyTopic)
	}
	if len(active) == 0 {
		fmt.Println("sent via nothing (check your sinks config)")
		return
	}
	fmt.Println("sent via", strings.Join(active, "+"))
}

// runSinks shows or sets the notification sink mode (local|ntfy|both).
func runSinks(args []string) {
	if len(args) == 0 {
		fmt.Printf("sinks: %s\n", cfg.sinks)
		if cfg.usesNtfy() && cfg.ntfyTopic == "" {
			fmt.Println("note: ntfy enabled but no topic — run: remind ntfy setup")
		}
		return
	}
	mode := strings.ToLower(args[0])
	if !validSinks(mode) {
		mustOK(fmt.Errorf("invalid sinks %q (local|ntfy|both)", mode))
	}
	path, err := saveConfigValues(map[string]string{"sinks": mode})
	mustOK(err)
	fmt.Printf("sinks set to %q (%s)\n", mode, path)
	if mode != sinkLocal && cfg.ntfyTopic == "" {
		fmt.Println("ntfy has no topic yet — run: remind ntfy setup")
	}
}

func checkMark(ok bool) string {
	if ok {
		return "✓"
	}
	return "✗"
}

// runStatus prints a health report: scheduler state, last check, sinks, counts.
func runStatus() {
	now := time.Now()
	fmt.Println("remind", version)

	installed, loaded, detail := schedulerStatus()
	fmt.Println("\nScheduler:")
	fmt.Printf("  %s installed   %s\n", checkMark(installed), detail)
	fmt.Printf("  %s running\n", checkMark(loaded))
	if t, ok := readLastCheck(); ok {
		fmt.Printf("  last check  %s (%s ago)\n", t.Format("2006-01-02 15:04"), shortDur(now.Sub(t)))
	} else {
		fmt.Println("  last check  never")
	}

	fmt.Println("\nNotifications:")
	fmt.Printf("  sinks  %s\n", cfg.sinks)
	if cfg.usesLocal() {
		name, ok := localNotifier()
		fmt.Printf("  %s local  %s\n", checkMark(ok), name)
	}
	if cfg.usesNtfy() {
		if cfg.ntfyTopic != "" {
			fmt.Printf("  %s ntfy   %s\n", checkMark(true), ntfyURL(cfg))
		} else {
			fmt.Printf("  %s ntfy   no topic (run: remind ntfy setup)\n", checkMark(false))
		}
	}

	rs, _ := loadReminders()
	var pending, paused, done, overdue int
	for _, r := range rs {
		switch {
		case r.Done:
			done++
		case r.Disabled:
			paused++
		default:
			pending++
			if r.Due.Before(now) {
				overdue++
			}
		}
	}
	fmt.Printf("\nReminders: %d pending (%d overdue) · %d paused · %d done\n", pending, overdue, paused, done)

	switch {
	case !installed:
		fmt.Println("\n⚠ scheduler not installed — reminders won't fire. Run: remind install")
	case !loaded:
		fmt.Println("\n⚠ scheduler installed but not running — re-run: remind install")
	default:
		if t, ok := readLastCheck(); ok && now.Sub(t) > 5*time.Minute {
			fmt.Printf("\n⚠ last check was %s ago — scheduler may be stalled\n", shortDur(now.Sub(t)))
		}
	}
}

func runTUI() {
	p := tea.NewProgram(newModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `remind — terminal reminders with OS + phone notifications

Usage:
  remind                          open the TUI
  remind add "msg" "when" [--repeat daily]
  remind ls                       list reminders
  remind rm <id>                  delete a reminder
  remind done <id>                mark a reminder done
  remind snooze <id> <dur>        postpone (e.g. remind snooze 3 10m)
  remind edit <id> [--msg|--when|--repeat ...]   change a reminder
  remind disable <id>             pause (kept on record, never fires)
  remind enable <id>              resume a paused reminder
  remind status                   health check: scheduler, last run, sinks, counts
  remind check                    fire due reminders (run by the scheduler)
  remind ntfy setup [--force]     generate a phone-push topic + show QR to scan
  remind ntfy                     show the current ntfy topic, URL and QR
  remind sinks [local|ntfy|both]  show or set where notifications go
  remind install                  install the background scheduler (launchd/systemd)
  remind uninstall                remove the scheduler
  remind test [msg]               send a test notification
  remind --version

When expressions:
  in 30m · in 1h30m · in 2d · today 15:00 · tomorrow 9am
  fri 18:00 · monday · 15:00 · 9am · 2026-06-10 14:30

Repeat (--repeat):
  daily · weekdays · weekly · monthly · yearly · hourly
  every 2w · every 3d · every 6h · every 2mo      (interval)
  mon,wed,fri · sat,sun                            (weekday set)

Notifications (remind sinks local|ntfy|both — default both):
  local  native OS banner
  ntfy   push to your phone — set up with: remind ntfy setup
  both   both of the above

Config (%s):
  dir = "~/.local/share/remind"
  ntfy_server = "https://ntfy.sh"
  ntfy_topic  = "my-secret-topic"
  sinks = "both"   # local | ntfy | both

First run:
  remind install                  # set up the background checker
  remind ntfy setup               # optional: phone push (scan the QR)
  remind add "stand up" "in 1h"
`, resolveConfigPath())
}
