// Package executor runs commands while reporting isolation honestly.
package executor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

type Result struct {
	ExitCode  int    `json:"exit_code"`
	Isolation string `json:"isolation"`
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	Error     string `json:"error,omitempty"`
}

func run(ctx context.Context, name string, args []string) (string, string, int, string) {
	command := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if err == nil {
		return stdout.String(), stderr.String(), 0, ""
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return stdout.String(), stderr.String(), 124, "timeout"
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return stdout.String(), stderr.String(), exitErr.ExitCode(), ""
	}
	return stdout.String(), stderr.String(), 1, "CommandFailed: " + err.Error()
}

// Local runs the command as a local child process. It never claims isolation.
func Local(timeout time.Duration, command []string) Result {
	if len(command) == 0 {
		return Result{ExitCode: 1, Isolation: "", Error: "CommandRequired"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	stdout, stderr, code, errorCode := run(ctx, command[0], command[1:])
	return Result{ExitCode: code, Isolation: "", Stdout: stdout, Stderr: stderr, Error: errorCode}
}

func findRuntime(runtime string) (string, error) {
	if runtime != "" {
		path, err := exec.LookPath(runtime)
		if err != nil {
			return "", fmt.Errorf("container runtime %q not found: %w", runtime, err)
		}
		return path, nil
	}
	for _, candidate := range []string{"podman", "docker"} {
		if path, err := exec.LookPath(candidate); err == nil {
			return path, nil
		}
	}
	return "", errors.New("no container runtime found (podman/docker)")
}

// Container runs the command through a real container runtime. It reports
// "container" only when the runtime returned a process exit code; runtime
// discovery or launch failures leave isolation empty.
func Container(timeout time.Duration, runtime, image string, command []string) Result {
	if image == "" {
		return Result{ExitCode: 1, Isolation: "", Error: "ContainerImageRequired"}
	}
	if len(command) == 0 {
		return Result{ExitCode: 1, Isolation: "", Error: "CommandRequired"}
	}
	runtimePath, err := findRuntime(runtime)
	if err != nil {
		return Result{ExitCode: 1, Isolation: "", Error: "ContainerIsolationUnavailable: " + err.Error()}
	}
	args := []string{"run", "--rm", "--network=none", image}
	args = append(args, command...)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	stdout, stderr, code, errorCode := run(ctx, runtimePath, args)
	if errorCode != "" {
		return Result{ExitCode: code, Isolation: "", Stdout: stdout, Stderr: stderr, Error: errorCode}
	}
	return Result{ExitCode: code, Isolation: "container", Stdout: stdout, Stderr: stderr}
}
