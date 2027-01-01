package platform

import (
	"errors"
	"fmt"
	"syscall"
	"time"
)

// WindowsProcessCollector implements ProcessCollector
// using read-only native Windows APIs.
type WindowsProcessCollector struct{}

var _ ProcessCollector = WindowsProcessCollector{}

// requireWindowsProcessRunning checks termination state
// without waiting for or modifying the target process.
func requireWindowsProcessRunning(
	handle syscall.Handle,
	ops windowsProcessOps,
) error {
	state, err := ops.waitForSingleObject(handle, 0)

	if err != nil {
		return fmt.Errorf("query process state: %w", err)
	}

	switch state {
	case syscall.WAIT_TIMEOUT:
		return nil
	case syscall.WAIT_OBJECT_0:
		return fmt.Errorf("process has terminated")
	default:
		return fmt.Errorf(
			"unexpected process wait state: %d", state,
		)
	}
}

func (WindowsProcessCollector) CollectProcess(
	pid int,
) (ProcessInfo, error) {
	return collectWindowsProcessWithOps(
		pid, nativeWindowsProcessOps(),
	)
}

func collectWindowsProcessWithOps(
	pid int,
	ops windowsProcessOps,
) (result ProcessInfo, resultErr error) {
	unknown := ProcessInfo{
		ObservedAt: ops.now().UTC(),
		PID:        pid,
	}

	if pid <= 0 || uint64(pid) > uint64(^uint32(0)) {
		return unknown, fmt.Errorf(
			"invalid process ID: %d", pid,
		)
	}

	handle, err := ops.openProcess(
		windowsProcessQueryLimitedInformation|
			syscall.SYNCHRONIZE,
		false,
		uint32(pid),
	)

	if err != nil {
		snapshot, snapshotErr := ops.snapshot(pid)

		// Only cleanup or name-representation errors establish that
		// snapshot retrieval itself completed successfully.
		if snapshotErr != nil && !isNonFatalWindowsSnapshotErr(snapshotErr) {
			return unknown, errors.Join(
				fmt.Errorf("open process: %w", err),
				fmt.Errorf("snapshot: %w", snapshotErr),
			)
		}

		if snapshot.PID != pid {
			return unknown, errors.Join(
				fmt.Errorf(
					"snapshot PID mismatch: requested %d, received %d; open process: %w",
					pid, snapshot.PID, err,
				),
				snapshotErr,
			)
		}

		if snapshot.Exists != nil && !*snapshot.Exists {
			// Verified absence resolves the existence
			// question despite the failed process open.
			return snapshot, snapshotErr
		}

		openFailure := fmt.Errorf(
			"restricted process handle unavailable: %w",
			err,
		)

		if snapshotErr != nil {
			return snapshot, errors.Join(
				openFailure, snapshotErr,
			)
		}

		return snapshot, openFailure
	}

	var snapshotNonFatalErr error

	defer func() {
		// Preserve non-fatal snapshot errors (cleanup or name representation)
		// even when a subsequent collection operation fails.
		if snapshotNonFatalErr != nil {
			if resultErr == nil {
				resultErr = snapshotNonFatalErr
			} else {
				resultErr = errors.Join(
					resultErr, snapshotNonFatalErr,
				)
			}
		}

		if closeErr := ops.closeHandle(handle); closeErr != nil {
			wrapped := fmt.Errorf(
				"close process handle: %w", closeErr,
			)

			if resultErr == nil {
				resultErr = wrapped
			} else {
				resultErr = errors.Join(resultErr, wrapped)
			}
		}
	}()

	if err := requireWindowsProcessRunning(handle, ops); err != nil {
		return unknown, err
	}

	snapshot, err := ops.snapshot(pid)

	if err != nil {
		if !isNonFatalWindowsSnapshotErr(err) {
			return unknown, err
		}

		snapshotNonFatalErr = err
	}

	if snapshot.PID != pid {
		return unknown, fmt.Errorf(
			"snapshot PID mismatch: requested %d, received %d",
			pid, snapshot.PID,
		)
	}

	if snapshot.Exists == nil || !*snapshot.Exists {
		return unknown, fmt.Errorf(
			"process snapshot inconsistent with retained handle",
		)
	}

	var creationTime, exitTime, kernelTime, userTime syscall.Filetime

	err = ops.getProcessTimes(
		handle,
		&creationTime,
		&exitTime,
		&kernelTime,
		&userTime,
	)

	if err != nil {
		return unknown, fmt.Errorf(
			"retrieve process times: %w", err,
		)
	}

	if creationTime.HighDateTime == 0 &&
		creationTime.LowDateTime == 0 {
		return unknown, fmt.Errorf(
			"process creation time unavailable",
		)
	}

	started := time.Unix(
		0, creationTime.Nanoseconds(),
	).UTC()

	if err := requireWindowsProcessRunning(handle, ops); err != nil {
		return unknown, err
	}

	observed := ops.now().UTC()

	if started.After(snapshot.ObservedAt) ||
		started.After(observed) {
		return unknown, fmt.Errorf(
			"process creation time inconsistent with observation",
		)
	}

	elapsed := observed.Sub(started).Milliseconds()

	snapshot.ObservedAt = observed
	snapshot.StartedAt = &started
	snapshot.ElapsedMS = &elapsed

	return snapshot, nil
}

func isNonFatalWindowsSnapshotErr(err error) bool {
	if err == nil {
		return true
	}
	if _, ok := err.(*windowsSnapshotCleanupError); ok {
		return true
	}
	if err == ErrProcessNameRepresentation {
		return true
	}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		sub := joined.Unwrap()
		if len(sub) == 0 {
			return false
		}
		for _, item := range sub {
			if !isNonFatalWindowsSnapshotErr(item) {
				return false
			}
		}
		return true
	}
	return false
}
