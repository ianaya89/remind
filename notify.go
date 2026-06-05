package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"time"
)

const notifyTitle = "Reminder"

// notify dispatches r to every configured sink. It returns the first error but
// always attempts all sinks, so one failing channel doesn't mute the others.
func notify(cfg config, r Reminder) error {
	var firstErr error
	if cfg.usesLocal() {
		if err := notifyLocal(notifyTitle, r.Message); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if cfg.usesNtfy() && cfg.ntfyTopic != "" {
		if err := notifyNtfy(cfg, r.Message); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// localNotifier reports which native notifier will be used and whether it's
// available on this machine.
func localNotifier() (name string, ok bool) {
	switch runtime.GOOS {
	case "darwin":
		if _, err := exec.LookPath("terminal-notifier"); err == nil {
			return "terminal-notifier", true
		}
		if _, err := exec.LookPath("osascript"); err == nil {
			return "osascript", true
		}
		return "osascript (not found)", false
	case "linux":
		if _, err := exec.LookPath("notify-send"); err == nil {
			return "notify-send", true
		}
		return "notify-send (not found — install libnotify)", false
	default:
		return "unsupported on " + runtime.GOOS, false
	}
}

// notifyLocal raises a native OS banner: osascript/terminal-notifier on macOS,
// notify-send on Linux.
func notifyLocal(title, msg string) error {
	switch runtime.GOOS {
	case "darwin":
		if path, err := exec.LookPath("terminal-notifier"); err == nil {
			return exec.Command(path, "-title", title, "-message", msg).Run()
		}
		script := fmt.Sprintf("display notification %s with title %s", osaQuote(msg), osaQuote(title))
		return exec.Command("osascript", "-e", script).Run()
	case "linux":
		if path, err := exec.LookPath("notify-send"); err == nil {
			return exec.Command(path, title, msg).Run()
		}
		return fmt.Errorf("notify-send not found; install libnotify")
	default:
		return fmt.Errorf("local notifications unsupported on %s", runtime.GOOS)
	}
}

func notifyNtfy(cfg config, msg string) error {
	url := cfg.ntfyServer + "/" + cfg.ntfyTopic
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBufferString(msg))
	if err != nil {
		return err
	}
	req.Header.Set("Title", notifyTitle)
	req.Header.Set("Tags", "alarm_clock")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("ntfy: %s", resp.Status)
	}
	return nil
}

// osaQuote wraps a string in AppleScript double quotes, escaping as needed.
func osaQuote(s string) string {
	var b bytes.Buffer
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n':
			b.WriteString("\\n")
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
