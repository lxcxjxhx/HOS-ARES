//go:build windows

package executor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"syscall"
	"time"
	"unsafe"
)

const (
	createSuspended       = 0x00000004
	jobObjectExtendedInfo = 9
	jobObjectLimitKillOnClose = 0x00002000
	processSetQuota       = 0x0100
	processTerminate      = 0x0001
	processSuspendResume  = 0x0800
)

type jobObjectBasicLimitInformation struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type ioCounters struct {
	ReadOperationCount  uint64
	WriteOperationCount uint64
	OtherOperationCount uint64
	ReadTransferCount   uint64
	WriteTransferCount  uint64
	OtherTransferCount  uint64
}

type jobObjectExtendedLimitInformation struct {
	BasicLimitInformation jobObjectBasicLimitInformation
	IoInfo                ioCounters
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

// JobObject runs a command inside a Windows Job Object with
// JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE. It reports job-object only after the
// process was assigned and resumed; failures fail closed with empty isolation.
func JobObject(timeout time.Duration, command []string) Result {
	if len(command) == 0 {
		return Result{ExitCode: 1, Isolation: "", Error: "CommandRequired"}
	}
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	procCreateJob := kernel32.NewProc("CreateJobObjectW")
	procSetInfo := kernel32.NewProc("SetInformationJobObject")
	procAssign := kernel32.NewProc("AssignProcessToJobObject")
	ntdll := syscall.NewLazyDLL("ntdll.dll")
	procResume := ntdll.NewProc("NtResumeProcess")

	jobHandle, _, err := procCreateJob.Call(0, 0)
	if jobHandle == 0 {
		return Result{ExitCode: 1, Isolation: "", Error: "JobObjectCreationFailed: " + err.Error()}
	}
	defer syscall.CloseHandle(syscall.Handle(jobHandle))

	var limits jobObjectExtendedLimitInformation
	limits.BasicLimitInformation.LimitFlags = jobObjectLimitKillOnClose
	if ok, _, err := procSetInfo.Call(
		jobHandle, jobObjectExtendedInfo,
		uintptr(unsafe.Pointer(&limits)),
		uintptr(unsafe.Sizeof(limits)),
	); ok == 0 {
		return Result{ExitCode: 1, Isolation: "", Error: "JobObjectLimitFailed: " + err.Error()}
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createSuspended}
	if err := cmd.Start(); err != nil {
		return Result{ExitCode: 1, Isolation: "", Stdout: stdout.String(), Stderr: stderr.String(), Error: "JobObjectStartFailed: " + err.Error()}
	}
	processHandle, err := syscall.OpenProcess(processSetQuota|processTerminate|processSuspendResume, false, uint32(cmd.Process.Pid))
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return Result{ExitCode: 1, Isolation: "", Stdout: stdout.String(), Stderr: stderr.String(), Error: "JobObjectOpenProcessFailed: " + err.Error()}
	}
	defer syscall.CloseHandle(processHandle)
	if ok, _, err := procAssign.Call(jobHandle, uintptr(processHandle)); ok == 0 {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return Result{ExitCode: 1, Isolation: "", Stdout: stdout.String(), Stderr: stderr.String(), Error: "JobObjectAssignFailed: " + err.Error()}
	}
	status, _, _ := procResume.Call(uintptr(processHandle))
	if status != 0 {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return Result{ExitCode: 1, Isolation: "", Stdout: stdout.String(), Stderr: stderr.String(), Error: fmt.Sprintf("JobObjectResumeFailed: status=0x%x", status)}
	}

	err = cmd.Wait()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return Result{ExitCode: 124, Isolation: "job-object", Stdout: stdout.String(), Stderr: stderr.String(), Error: "timeout"}
	}
	var exitErr *exec.ExitError
	if err == nil {
		return Result{ExitCode: 0, Isolation: "job-object", Stdout: stdout.String(), Stderr: stderr.String()}
	}
	if errors.As(err, &exitErr) {
		return Result{ExitCode: exitErr.ExitCode(), Isolation: "job-object", Stdout: stdout.String(), Stderr: stderr.String()}
	}
	return Result{ExitCode: 1, Isolation: "job-object", Stdout: stdout.String(), Stderr: stderr.String(), Error: "JobObjectWaitFailed: " + err.Error()}
}
