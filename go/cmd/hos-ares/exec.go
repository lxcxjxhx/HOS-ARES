package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/lxcxjxhx/hos-ares/go/internal/executor"
)

func runExec(args []string) int {
	fs := flag.NewFlagSet("exec", flag.ContinueOnError)
	tier := fs.String("tier", "local", "isolation tier: local, container, job-object")
	runtime := fs.String("runtime", "", "container runtime executable (default: podman then docker)")
	image := fs.String("image", "", "container image reference")
	timeoutSeconds := fs.Int("timeout", 30, "execution timeout in seconds")
	asJSON := fs.Bool("json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	command := fs.Args()
	if len(command) == 0 {
		fmt.Fprintln(os.Stderr, "command is required (use -- <command> [args...])")
		return 2
	}
	timeout := time.Duration(*timeoutSeconds) * time.Second
	if timeout <= 0 {
		fmt.Fprintln(os.Stderr, "--timeout must be positive")
		return 2
	}
	var result executor.Result
	switch *tier {
	case "local":
		result = executor.Local(timeout, command)
	case "container":
		result = executor.Container(timeout, *runtime, *image, command)
	case "job-object":
		result = executor.Result{ExitCode: 1, Isolation: "", Error: "JobObjectIsolationUnavailable"}
	default:
		fmt.Fprintf(os.Stderr, "unknown tier: %s\n", *tier)
		return 2
	}
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		_ = enc.Encode(result)
	} else {
		if result.Stdout != "" {
			fmt.Print(result.Stdout)
		}
		if result.Stderr != "" {
			fmt.Fprint(os.Stderr, result.Stderr)
		}
		if result.Error != "" {
			fmt.Fprintln(os.Stderr, "error:", result.Error)
		}
	}
	return result.ExitCode
}
