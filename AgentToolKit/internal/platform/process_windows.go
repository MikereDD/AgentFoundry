package platform

import (
	"errors"
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

const windowsErrorNoMoreFiles syscall.Errno = 18

// windowsSnapshotCleanupError identifies a snapshot
// handle cleanup failure without invalidating an
// otherwise successful observation.
type windowsSnapshotCleanupError struct {
	cause error
}

func (e *windowsSnapshotCleanupError) Error() string {
	return fmt.Sprintf("close snapshot handle: %v", e.cause)
}

func (e *windowsSnapshotCleanupError) Unwrap() error {
	return e.cause
}

type windowsSnapshotOps struct {
	create func(uint32, uint32) (syscall.Handle, error)
	first  func(syscall.Handle, *syscall.ProcessEntry32) error
	next   func(syscall.Handle, *syscall.ProcessEntry32) error
	close  func(syscall.Handle) error
	now    func() time.Time
}

// collectWindowsSnapshot observes process metadata using
// a native Windows process snapshot.
//
// A successful enumeration establishes presence or
// absence within that snapshot, not continued liveness.
func collectWindowsSnapshot(pid int) (ProcessInfo, error) {
	return collectWindowsSnapshotWithOps(pid, windowsSnapshotOps{
		create: syscall.CreateToolhelp32Snapshot,
		first:  syscall.Process32First,
		next:   syscall.Process32Next,
		close:  syscall.CloseHandle,
		now:    time.Now,
	})
}

func collectWindowsSnapshotWithOps(
	pid int,
	ops windowsSnapshotOps,
) (info ProcessInfo, resultErr error) {
	info = ProcessInfo{
		ObservedAt: ops.now().UTC(),
		PID:        pid,
	}

	if pid <= 0 || uint64(pid) > uint64(^uint32(0)) {
		return info, fmt.Errorf("invalid process ID: %d", pid)
	}

	snapshot, err := ops.create(
		syscall.TH32CS_SNAPPROCESS,
		0,
	)

	if err != nil {
		return info, fmt.Errorf(
			"create process snapshot: %w", err,
		)
	}

	defer func() {
		if closeErr := ops.close(snapshot); closeErr != nil {
			wrapped := &windowsSnapshotCleanupError{
				cause: closeErr,
			}

			if resultErr == nil {
				resultErr = wrapped
			} else {
				resultErr = errors.Join(resultErr, wrapped)
			}
		}
	}()

	info.ObservedAt = ops.now().UTC()

	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	err = ops.first(snapshot, &entry)

	for {
		if err != nil {
			if errors.Is(err, windowsErrorNoMoreFiles) {
				exists := false
				info.Exists = &exists
				return info, nil
			}

			return info, fmt.Errorf(
				"enumerate process snapshot: %w", err,
			)
		}

		if entry.ProcessID == uint32(pid) {
			exists := true
			parent := int(entry.ParentProcessID)
			name, nameErr := decodeWindowsProcessName(entry.ExeFile[:])

			info.Exists = &exists
			info.ParentPID = &parent

			if nameErr == nil && name != "" {
				info.Name = &name
			}

			return info, nameErr
		}

		err = ops.next(snapshot, &entry)
	}
}

func decodeWindowsProcessName(raw []uint16) (string, error) {
	for i := 0; i < len(raw); i++ {
		u := raw[i]
		if u == 0 {
			return syscall.UTF16ToString(raw[:i]), nil
		}
		if u >= 0xD800 && u <= 0xDBFF {
			if i+1 >= len(raw) || raw[i+1] < 0xDC00 || raw[i+1] > 0xDFFF {
				return "", ErrProcessNameRepresentation
			}
			i++
		} else if u >= 0xDC00 && u <= 0xDFFF {
			return "", ErrProcessNameRepresentation
		}
	}
	return syscall.UTF16ToString(raw), nil
}
