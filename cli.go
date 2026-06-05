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
		if r.Done {
			state = "x"
		}
		rep := ""
		if r.Repeat != "" {
			rep = "  ↻" + r.Repeat
		}
		fmt.Printf("[%s] #%-3d %-22s %s%s\n", state, r.ID, humanWhen(r.Due, now), r.Message, rep)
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

// runCheck fires every due, not-done reminder. One-shots are marked done;
// recurring ones advance to their next occurrence. Invoked by the scheduler.
func runCheck() {
	rs, err := loadReminders()
	mustOK(err)
	now := time.Now()
	changed := false
	for i := range rs {
		r := &rs[i]
		if r.Done || r.Due.After(now) {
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
