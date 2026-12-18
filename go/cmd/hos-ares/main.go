package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/lxcxjxhx/hos-ares/go/internal/doctor"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: hos-ares doctor [--json] [--corpus contracts/corpus]")
		fmt.Fprintln(os.Stderr, "       hos-ares approval request|decide|list [flags]")
		fmt.Fprintln(os.Stderr, "       hos-ares capsule seal|verify|verify-chain [flags]")
		fmt.Fprintln(os.Stderr, "       hos-ares exec --tier local|container|job-object [flags] -- <command> [args...]")
		fmt.Fprintln(os.Stderr, "       hos-ares selfcheck [--json] [--corpus contracts/corpus]")
		os.Exit(2)
	}
	if os.Args[1] == "approval" {
		os.Exit(runApproval(os.Args[2:]))
	}
	if os.Args[1] == "capsule" {
		os.Exit(runCapsule(os.Args[2:]))
	}
	if os.Args[1] == "exec" {
		os.Exit(runExec(os.Args[2:]))
	}
	if os.Args[1] == "selfcheck" {
		os.Exit(runSelfcheck(os.Args[2:]))
	}
	if os.Args[1] != "doctor" {
		fmt.Fprintln(os.Stderr, "usage: hos-ares doctor [--json] [--corpus contracts/corpus]")
		fmt.Fprintln(os.Stderr, "       hos-ares approval request|decide|list [flags]")
		fmt.Fprintln(os.Stderr, "       hos-ares capsule seal|verify|verify-chain [flags]")
		fmt.Fprintln(os.Stderr, "       hos-ares exec --tier local|container|job-object [flags] -- <command> [args...]")
		fmt.Fprintln(os.Stderr, "       hos-ares selfcheck [--json] [--corpus contracts/corpus]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	corpus := fs.String("corpus", "contracts/corpus", "G6 corpus directory")
	asJSON := fs.Bool("json", false, "emit CLI doctor v1 JSON")
	if err := fs.Parse(os.Args[2:]); err != nil {
		os.Exit(2)
	}
	report := doctor.Run(*corpus)
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		for _, result := range report.Results {
			fmt.Printf("[%s] %s: %s\n", result.Status, result.Name, result.Detail)
			if result.Fix != "" {
				fmt.Printf("    fix: %s\n", result.Fix)
			}
		}
		fmt.Println(report.Verdict)
	}
	os.Exit(report.Exit)
}
