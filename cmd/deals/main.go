package main

import (
	"fmt"
	"os"
)

const help = `deals - find deals with semantic search

Usage:
  deals <command> [options]

Commands:
  buy      Post a "wanted" listing so sellers can find you
  sell     Find buyers for something you have
  version  Show the installed version
  help     Show this help

Buy:
  deals buy --content TEXT --email EMAIL --phone PHONE
    Your content is visible to sellers. Email and phone are stored
    privately and never shown in search results.

Sell:
  deals sell --content TEXT        Search for buyers (nothing is saved)
  deals sell add --content TEXT    Save a listing locally (no search)
  deals sell ID                    Search using saved listing ID
  deals sell list                  Show saved listings
  deals sell delete ID             Delete a saved listing

Environment:
  DEALS_API_URL   Use a different API server (default: production)
`

var commands = map[string]func(args []string) error{
	"buy":  runBuy,
	"sell": runSell,
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, help)
		os.Exit(2)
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
