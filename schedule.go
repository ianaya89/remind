package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// schedulerStatus reports whether the background checker is installed and
// currently loaded/active, plus the path to its unit file.
func schedulerStatus() (installed, loaded bool, detail string) {
	switch runtime.GOOS {
	case "darwin":
		path := launchdPlistPath()
		installed = fileExists(path)
		if installed {
			loaded = exec.Command("launchctl", "list", launchdLabel).Run() == nil
		}
		return installed, loaded, path
	case "linux":
		timer := filepath.Join(systemdDir(), "remind.timer")
		installed = fileExists(timer)
		if installed {
			out, _ := exec.Command("systemctl", "--user", "is-active", "remind.timer").Output()
			loaded = strings.TrimSpace(string(out)) == "active"
		}
		return installed, loaded, timer
	default:
		return false, false, "unsupported on " + runtime.GOOS
	}
}

const launchdLabel = "com.ianaya89.remind"

// installScheduler registers a per-user job that runs `remind check` every
// minute, surviving logout/reboot. macOS: launchd agent. Linux: systemd --user
// service + timer.
func installScheduler() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, _ = filepath.EvalSymlinks(exe)
	switch runtime.GOOS {
	case "darwin":
		return installLaunchd(exe)
	case "linux":
		return installSystemd(exe)
	default:
		return fmt.Errorf("scheduler install unsupported on %s", runtime.GOOS)
	}
}

func uninstallScheduler() error {
	switch runtime.GOOS {
	case "darwin":
		return uninstallLaunchd()
	case "linux":
		return uninstallSystemd()
	default:
		return fmt.Errorf("scheduler uninstall unsupported on %s", runtime.GOOS)
	}
}

func launchdPlistPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", launchdLabel+".plist")
}

func installLaunchd(exe string) error {
	path := launchdPlistPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	logPath := filepath.Join(rootDir(), "remind.log")
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
		<string>check</string>
	</array>
	<key>StartInterval</key>
	<integer>60</integer>
	<key>RunAtLoad</key>
	<true/>
	<key>StandardErrorPath</key>
	<string>%s</string>
	<key>StandardOutPath</key>
	<string>%s</string>
</dict>
</plist>
`, launchdLabel, exe, logPath, logPath)

	if err := os.WriteFile(path, []byte(plist), 0o644); err != nil {
		return err
	}
	// reload: unload first (ignore error), then load.
	_ = exec.Command("launchctl", "unload", path).Run()
	if err := exec.Command("launchctl", "load", path).Run(); err != nil {
		return fmt.Errorf("launchctl load: %w", err)
	}
	fmt.Printf("launchd agent installed: %s\n", path)
	return nil
}

func uninstallLaunchd() error {
	path := launchdPlistPath()
	_ = exec.Command("launchctl", "unload", path).Run()
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	fmt.Println("launchd agent removed")
	return nil
}

func systemdDir() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "systemd", "user")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "systemd", "user")
}

func installSystemd(exe string) error {
	dir := systemdDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	service := fmt.Sprintf(`[Unit]
Description=remind — fire due reminders

[Service]
Type=oneshot
ExecStart=%s check
`, exe)
	timer := `[Unit]
Description=remind — check due reminders every minute

[Timer]
OnBootSec=60
OnUnitActiveSec=60
AccuracySec=10s
Persistent=true

[Install]
WantedBy=timers.target
`
	if err := os.WriteFile(filepath.Join(dir, "remind.service"), []byte(service), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "remind.timer"), []byte(timer), 0o644); err != nil {
		return err
	}
	_ = exec.Command("systemctl", "--user", "daemon-reload").Run()
	if err := exec.Command("systemctl", "--user", "enable", "--now", "remind.timer").Run(); err != nil {
		return fmt.Errorf("systemctl enable: %w", err)
	}
	fmt.Printf("systemd user timer installed: %s/remind.timer\n", dir)
	return nil
}

func uninstallSystemd() error {
	dir := systemdDir()
	_ = exec.Command("systemctl", "--user", "disable", "--now", "remind.timer").Run()
	for _, f := range []string{"remind.timer", "remind.service"} {
		if err := os.Remove(filepath.Join(dir, f)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	_ = exec.Command("systemctl", "--user", "daemon-reload").Run()
	fmt.Println("systemd user timer removed")
	return nil
}
