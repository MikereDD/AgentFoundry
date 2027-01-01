package platform

import (
	"syscall"
	"time"
)

// PROCESS_QUERY_LIMITED_INFORMATION
const windowsProcessQueryLimitedInformation uint32 = 0x1000

// windowsProcessOps defines the native operations used
// by the Windows process collector.
//
// Production uses real Windows APIs. Tests may supply
// deterministic implementations without touching
// external processes.
type windowsProcessOps struct {
	openProcess func(
		access uint32,
		inheritHandle bool,
		pid uint32,
	) (syscall.Handle, error)

	closeHandle func(
		handle syscall.Handle,
	) error

	waitForSingleObject func(
		handle syscall.Handle,
		milliseconds uint32,
	) (uint32, error)

	snapshot func(
		pid int,
	) (ProcessInfo, error)

	getProcessTimes func(
		handle syscall.Handle,
		creationTime *syscall.Filetime,
		exitTime *syscall.Filetime,
		kernelTime *syscall.Filetime,
		userTime *syscall.Filetime,
	) error

	now func() time.Time
}

// nativeWindowsProcessOps returns the production
// implementation of the process operations.
func nativeWindowsProcessOps() windowsProcessOps {
	return windowsProcessOps{
		openProcess:         syscall.OpenProcess,
		closeHandle:         syscall.CloseHandle,
		waitForSingleObject: syscall.WaitForSingleObject,
		snapshot:            collectWindowsSnapshot,
		getProcessTimes:     syscall.GetProcessTimes,
		now:                 time.Now,
	}
}
