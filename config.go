package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type config struct {
	dataDir    string
	ntfyServer string
	ntfyTopic  string
	sinks      string // where notifications go: local | ntfy | both
}

const defaultNtfyServer = "https://ntfy.sh"

// notification sink modes.
const (
	sinkLocal = "local"
	sinkNtfy  = "ntfy"
	sinkBoth  = "both"
)

func validSinks(s string) bool {
	return s == sinkLocal || s == sinkNtfy || s == sinkBoth
}

func (c config) usesLocal() bool { return c.sinks == sinkLocal || c.sinks == sinkBoth }
func (c config) usesNtfy() bool  { return c.sinks == sinkNtfy || c.sinks == sinkBoth }

func defaultDataDir() string {
	if d := os.Getenv("REMIND_DIR"); d != "" {
		return expandHome(d)
	}
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "remind")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "remind")
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, strings.TrimPrefix(p, "~"))
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return abs
}

// loadConfig resolves config with precedence env > config file > default.
func loadConfig() config {
	c := config{
		dataDir:    defaultDataDir(),
		ntfyServer: defaultNtfyServer,
		sinks:      sinkBoth,
	}

	fc := readConfigFile(resolveConfigPath())
	if fc["dir"] != "" {
		c.dataDir = expandHome(fc["dir"])
	}
	if fc["ntfy_server"] != "" {
		c.ntfyServer = fc["ntfy_server"]
	}
	if fc["ntfy_topic"] != "" {
		c.ntfyTopic = fc["ntfy_topic"]
	}
	if v := strings.ToLower(fc["sinks"]); validSinks(v) {
		c.sinks = v
	}

	if v := os.Getenv("REMIND_DIR"); v != "" {
		c.dataDir = expandHome(v)
	}
	if v := os.Getenv("REMIND_NTFY_SERVER"); v != "" {
		c.ntfyServer = v
	}
	if v := os.Getenv("REMIND_NTFY_TOPIC"); v != "" {
		c.ntfyTopic = v
	}
	if v := strings.ToLower(os.Getenv("REMIND_SINKS")); validSinks(v) {
		c.sinks = v
	}

	c.ntfyServer = strings.TrimRight(c.ntfyServer, "/")
	return c
}

// readConfigFile parses a minimal TOML-ish file: `key = value`, `#` comments,
// optional quotes.
func readConfigFile(path string) map[string]string {
	out := map[string]string{}
	if path == "" {
		return out
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		out[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), "\"'")
	}
	return out
}

func resolveConfigPath() string {
	if e := os.Getenv("REMIND_CONFIG"); e != "" {
		return expandHome(e)
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "remind", "config.toml")
}

func atoiSafe(s string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	return n, err == nil
}

// configKeyOrder is the stable order new keys are appended in.
var configKeyOrder = []string{"dir", "ntfy_server", "ntfy_topic", "sinks"}

// saveConfigValues updates the config file in place: existing key lines are
// rewritten, missing keys appended. Comments and unrelated lines are preserved.
func saveConfigValues(updates map[string]string) (string, error) {
	path := resolveConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return path, err
	}
	var lines []string
	if b, err := os.ReadFile(path); err == nil {
		lines = strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	}
	seen := map[string]bool{}
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		k, _, ok := strings.Cut(t, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if v, want := updates[k]; want {
			lines[i] = fmt.Sprintf("%s = %q", k, v)
			seen[k] = true
		}
	}
	for _, k := range configKeyOrder {
		if v, want := updates[k]; want && !seen[k] {
			lines = append(lines, fmt.Sprintf("%s = %q", k, v))
		}
	}
	return path, os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
}
