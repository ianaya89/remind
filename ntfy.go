package main

import (
	"crypto/rand"
	"fmt"
	"os"

	"github.com/mdp/qrterminal/v3"
)

func ntfyURL(c config) string {
	return c.ntfyServer + "/" + c.ntfyTopic
}

// genTopic returns a hard-to-guess topic. ntfy topics are public to anyone who
// knows the name, so the secret IS the name — make it long and random.
func genTopic() string {
	const alpha = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		// rand.Read never fails on supported platforms; fall back defensively.
		return "remind-changeme"
	}
	for i := range b {
		b[i] = alpha[int(b[i])%len(alpha)]
	}
	return "remind-" + string(b)
}

// runNtfy dispatches `remind ntfy [setup|show]`. Bare `remind ntfy` shows.
func runNtfy(args []string) {
	sub := "show"
	var force bool
	for _, a := range args {
		switch a {
		case "setup":
			sub = "setup"
		case "show":
			sub = "show"
		case "--force", "-f":
			force = true
		default:
			mustOK(fmt.Errorf("unknown ntfy arg %q (setup|show [--force])", a))
		}
	}
	switch sub {
	case "setup":
		ntfySetup(force)
	default:
		ntfyShow()
	}
}

func ntfySetup(force bool) {
	if cfg.ntfyTopic != "" && !force {
		fmt.Printf("ntfy already configured (topic %q).\n", cfg.ntfyTopic)
		fmt.Println("Re-run with --force to generate a new topic.")
		ntfyShow()
		return
	}
	server := cfg.ntfyServer
	if server == "" {
		server = defaultNtfyServer
	}
	topic := genTopic()
	path, err := saveConfigValues(map[string]string{
		"ntfy_server": server,
		"ntfy_topic":  topic,
	})
	mustOK(err)

	cfg.ntfyServer = server
	cfg.ntfyTopic = topic
	url := ntfyURL(cfg)

	fmt.Printf("Saved ntfy topic to %s\n\n", path)
	fmt.Println("1. Install the ntfy app:  https://ntfy.sh/  (iOS / Android / desktop)")
	fmt.Println("2. Subscribe to this topic — scan the QR, or add it by URL:")
	fmt.Printf("\n   %s\n\n", url)
	printQR(url)
	fmt.Println("\n3. Verify it reaches your phone:")
	fmt.Println("   remind test \"hello from remind\"")
	if !cfg.usesNtfy() {
		fmt.Printf("\nNote: sinks is %q — ntfy won't fire. Enable it with:  remind sinks both\n", cfg.sinks)
	}
}

func ntfyShow() {
	if cfg.ntfyTopic == "" {
		fmt.Println("ntfy not configured. Run:  remind ntfy setup")
		return
	}
	url := ntfyURL(cfg)
	fmt.Printf("topic:  %s\n", cfg.ntfyTopic)
	fmt.Printf("server: %s\n", cfg.ntfyServer)
	fmt.Printf("url:    %s\n\n", url)
	printQR(url)
}

func printQR(s string) {
	qrterminal.GenerateHalfBlock(s, qrterminal.L, os.Stdout)
}
