package main

import (
	"fmt"
	"os"
)

const help = `
▆▆▆▆▆▆▆▆▆▆▆▆
▆▆▆▆    ▆▆▆▆
▆▆▆▆▆  ▆▆▆▆▆
▆▆▆  ▆▆  ▆▆▆
▆▆▆▆▆▆▆▆▆▆▆▆

Metalogrom Deals - Semantic search marketplace

Commands:
  deals buy [flags]                Post a wanted listing
  deals sell --content TEXT        Search for buyers
  deals sell add --content TEXT    Save a listing locally
  deals sell list                  Show saved listings
  deals sell ID                    Search using a saved listing
  deals sell delete ID             Delete a saved listing
  deals unlock ID                  Pay for a listing's contact details
  deals unlocked list              Show your unlocked listings
  deals update                     Update to the latest version
  deals version                    Show the installed version
  deals help                       Show this help

Buy flags (all required):
  --content TEXT                   What you need (visible to sellers)
  --email EMAIL                    Your email (private until unlocked)
  --phone PHONE                    Your phone (private until unlocked)
  --budget MIN-MAX                 USD, max up to 5x min, e.g. 2000-10000

Docs: https://metalogrom.com/applications-and-software/deals/
`

var commands = map[string]func([]string) error{
	"buy":      runBuy,
	"sell":     runSell,
	"unlock":   runUnlock,
	"unlocked": runUnlocked,
	"update":   runUpdate,
}

func main() {
	if len(os.Args) < 2 {
		fmt.Print(help)
		return
	}

	name := os.Args[1]
	switch name {
	case "help", "-h", "--help":
		fmt.Print(help)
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
