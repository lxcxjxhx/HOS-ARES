package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/lxcxjxhx/hos-ares/go/internal/selfcheck"
)

func runSelfcheck(args []string) int {
	fs := flag.NewFlagSet("selfcheck", flag.ContinueOnError)
	corpus := fs.String("corpus", "contracts/corpus", "G6 corpus directory")
	asJSON := fs.Bool("json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	report := selfcheck.Run(*corpus)
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		for _, check := range report.Checks {
			fmt.Printf("[%s] %s: %s\n", check.Status, check.Name, check.Detail)
		}
	}
	if report.OK {
		return 0
	}
	return 1
}
