package main

import (
	"fmt"
	"os"
	"strings"
)

const logo = `
▆▆▆▆▆▆▆▆▆▆▆▆
▆▆▆▆    ▆▆▆▆
▆▆▆▆▆  ▆▆▆▆▆
▆▆▆  ▆▆  ▆▆▆
▆▆▆▆▆▆▆▆▆▆▆▆`

const help = `MOG Deals - Semantic search marketplace

Commands:
  deals buy --content TEXT --email EMAIL --phone PHONE   Post a wanted listing (email and phone stay private)
  deals sell --content TEXT                              Search for buyers
  deals sell add --content TEXT                          Save a listing locally
  deals sell list                                        Show saved listings
  deals sell ID                                          Search using a saved listing
  deals sell delete ID                                   Delete a saved listing
  deals unlock ID                                        Pay to unlock a listing's contact details
  deals unlocked list                                    Show your unlocked listings
  deals update                                           Update to the latest version
  deals version                                          Show the installed version
  deals help                                             Show this help

  Website: https://metalogrom.com/applications-and-software/deals/
`

var commands = map[string]func(args []string) error{
	"buy":      runBuy,
	"sell":     runSell,
	"unlock":   runUnlock,
	"unlocked": runUnlocked,
	"update":   runUpdate,
}

func printHelp() {
	// Plain text when piped or when colors are disabled.
	info, err := os.Stdout.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 || os.Getenv("NO_COLOR") != "" {
		fmt.Print(help)
		return
	}
	title, rest, _ := strings.Cut(help, "\n")
	fmt.Printf("\x1b[38;2;115;135;16m%s\n\n%s\x1b[0m\n%s", logo, title, rest)
}

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	name := os.Args[1]
	switch name {
	case "help", "-h", "--help":
		printHelp()
		return
	case "version", "-v", "--version":
		fmt.Println("deals", currentVersion())
		return
	}

	run, ok := commands[name]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", name, help)
		os.Exit(2)
	}

	if err := run(os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
