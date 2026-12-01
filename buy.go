package main

import (
	"flag"
	"fmt"
	"strings"
)

func runBuy(args []string) error {
	fs := flag.NewFlagSet("buy", flag.ExitOnError)
	content := fs.String("content", "", "what you are looking for (visible to sellers)")
	email := fs.String("email", "", "your email (stored privately)")
	phone := fs.String("phone", "", "your phone number (stored privately)")
	fs.Parse(args)

	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q (put text values in quotes)", fs.Arg(0))
	}

	body := map[string]string{
		"content": strings.TrimSpace(*content),
		"email":   strings.TrimSpace(*email),
		"phone":   strings.TrimSpace(*phone),
	}

	var missing []string
	for _, name := range []string{"content", "email", "phone"} {
		if body[name] == "" {
			missing = append(missing, "--"+name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required flags: %s", strings.Join(missing, ", "))
	}

	var res struct {
		ID int `json:"id"`
	}
	if err := post("/buy", body, &res); err != nil {
		return err
	}

	fmt.Printf("Listed as #%d\n", res.ID)
	return nil
}
