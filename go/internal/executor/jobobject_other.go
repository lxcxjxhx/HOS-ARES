//go:build !windows

package executor

import "time"

// JobObject is unavailable outside Windows and must fail closed.
func JobObject(timeout time.Duration, command []string) Result {
	return Result{ExitCode: 1, Isolation: "", Error: "JobObjectIsolationUnavailable"}
}
