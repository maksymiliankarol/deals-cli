package main

import (
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"
)

func runBuy(args []string) error {
	fs := flag.NewFlagSet("buy", flag.ExitOnError)
	content := fs.String("content", "", "what you are looking for (visible to sellers)")
	email := fs.String("email", "", "your email (stored privately)")
	phone := fs.String("phone", "", "your phone number (stored privately)")
	budget := fs.String("budget", "", "budget range in USD, e.g. 2000-10000 (visible to sellers)")
	fs.Parse(args)

	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q (put text values in quotes)", fs.Arg(0))
	}

	body := map[string]any{}
	var missing []string
	for _, f := range []struct{ name, value string }{
		{"content", *content},
		{"email", *email},
		{"phone", *phone},
		{"budget", *budget},
	} {
		value := strings.TrimSpace(f.value)
		if value == "" {
			missing = append(missing, "--"+f.name)
		}
		body[f.name] = value
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required flags: %s", strings.Join(missing, ", "))
	}

	minimum, maximum, err := parseBudget(body["budget"].(string))
	if err != nil {
		return err
	}
	delete(body, "budget")
	body["budget_min"], body["budget_max"] = minimum, maximum

	var res struct {
		ID int `json:"id"`
	}
	if err := post("/buy", body, &res); err != nil {
		return err
	}

	fmt.Printf("Listed as #%d\n", res.ID)
	return nil
}

// parseBudget turns "2000-10000" into 2000 and 10000.
func parseBudget(s string) (int, int, error) {
	low, high, _ := strings.Cut(s, "-")
	minimum, err1 := strconv.Atoi(low)
	maximum, err2 := strconv.Atoi(high)
	if err1 != nil || err2 != nil || minimum < 1 || minimum > maximum {
		return 0, 0, errors.New("--budget must look like 2000-10000")
	}
	return minimum, maximum, nil
}
