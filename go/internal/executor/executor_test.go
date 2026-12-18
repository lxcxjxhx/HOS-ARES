package executor

import (
	"runtime"
	"strings"
	"testing"
	"time"
)

func localCommand() []string {
	if runtime.GOOS == "windows" {
		return []string{"cmd", "/c", "echo", "local-ok"}
	}
	return []string{"sh", "-c", "printf local-ok"}
}

func TestLocalReportsNoIsolation(t *testing.T) {
	result := Local(5*time.Second, localCommand())
	if result.ExitCode != 0 || result.Isolation != "" || !strings.Contains(result.Stdout, "local-ok") {
		t.Fatalf("unexpected local result: %+v", result)
	}
}

func TestJobObjectFailsClosedOutsideWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows Job Object is exercised by the Windows exe smoke test")
	}
	result := JobObject(5*time.Second, localCommand())
	if result.ExitCode == 0 || result.Isolation != "" || result.Error != "JobObjectIsolationUnavailable" {
		t.Fatalf("expected non-Windows fail-closed job object: %+v", result)
	}
}

func TestContainerFailsClosedWithoutRuntime(t *testing.T) {
	result := Container(5*time.Second, "hos-ares-no-such-runtime", "example.invalid/test:1", []string{"true"})
	if result.ExitCode == 0 || result.Isolation != "" || !strings.Contains(result.Error, "ContainerIsolationUnavailable") {
		t.Fatalf("expected fail-closed container result: %+v", result)
	}
	if result := Container(5*time.Second, "", "", []string{"true"}); result.Error != "ContainerImageRequired" {
		t.Fatalf("expected image requirement, got %+v", result)
	}
}
