package platform

import (
	"reflect"
	"syscall"
	"testing"
	"time"
)

func TestWindowsProcessSuccess(t *testing.T) {
	initial := time.Date(
		2026, 12, 29, 15, 0, 0, 0, time.UTC,
	)

	snapshotAt := initial.Add(time.Second)
	observed := initial.Add(2 * time.Second)
	started := initial.Add(-10 * time.Second)

	const pid = 4242
	const handle syscall.Handle = 123

	exists := true
	name := "synthetic.exe"
	parent := 100

	type observation struct {
		info         ProcessInfo
		calls        []string
		handles      []syscall.Handle
		closed       []syscall.Handle
		clockCalls   int
		waitTimeouts []uint32
	}

	collect := func(t *testing.T) observation {
		t.Helper()

		var result observation

		ops := windowsProcessOps{
			now: func() time.Time {
				result.clockCalls++

				switch result.clockCalls {
				case 1:
					return initial
				case 2:
					return observed
				default:
					t.Fatal("unexpected clock operation")
					return time.Time{}
				}
			},

			openProcess: func(
				access uint32,
				inherit bool,
				requestedPID uint32,
			) (syscall.Handle, error) {
				result.calls = append(result.calls, "open")

				wantAccess :=
					windowsProcessQueryLimitedInformation |
						syscall.SYNCHRONIZE

				if access != wantAccess ||
					inherit ||
					requestedPID != uint32(pid) {
					t.Fatal("unexpected process-open arguments")
				}

				return handle, nil
			},

			closeHandle: func(
				got syscall.Handle,
			) error {
				result.calls = append(result.calls, "close")
				result.closed = append(result.closed, got)
				return nil
			},

			waitForSingleObject: func(
				got syscall.Handle,
				milliseconds uint32,
			) (uint32, error) {
				result.calls = append(result.calls, "wait")
				result.handles = append(result.handles, got)
				result.waitTimeouts = append(
					result.waitTimeouts, milliseconds,
				)

				return syscall.WAIT_TIMEOUT, nil
			},

			snapshot: func(
				requestedPID int,
			) (ProcessInfo, error) {
				result.calls = append(result.calls, "snapshot")

				if requestedPID != pid {
					t.Fatal("unexpected snapshot PID")
				}

				return ProcessInfo{
					ObservedAt: snapshotAt,
					PID:        pid,
					Exists:     &exists,
					ParentPID:  &parent,
					Name:       &name,
				}, nil
			},

			getProcessTimes: func(
				got syscall.Handle,
				creationTime *syscall.Filetime,
				exitTime *syscall.Filetime,
				kernelTime *syscall.Filetime,
				userTime *syscall.Filetime,
			) error {
				result.calls = append(result.calls, "times")
				result.handles = append(result.handles, got)

				*creationTime = syscall.NsecToFiletime(
					started.UnixNano(),
				)

				*exitTime = syscall.Filetime{}
				*kernelTime = syscall.Filetime{}
				*userTime = syscall.Filetime{}

				return nil
			},
		}

		info, err := collectWindowsProcessWithOps(pid, ops)

		if err != nil {
			t.Fatalf("unexpected collection error: %v", err)
		}

		result.info = info
		return result
	}

	t.Run("successful_observation", func(t *testing.T) {
		result := collect(t)
		got := result.info

		if got.PID != pid {
			t.Errorf("PID = %d, want %d", got.PID, pid)
		}

		if got.Exists == nil || !*got.Exists {
			t.Error("process existence not confirmed")
		}

		if got.Name == nil || *got.Name != name {
			t.Error("incorrect process name")
		}

		if got.ParentPID == nil || *got.ParentPID != parent {
			t.Error("incorrect parent PID")
		}

		if got.StartedAt == nil ||
			!got.StartedAt.Equal(started) {
			t.Error("incorrect creation timestamp")
		}

		if !got.ObservedAt.Equal(observed) {
			t.Error("incorrect final observation timestamp")
		}

		wantElapsed := observed.Sub(started).Milliseconds()

		if got.ElapsedMS == nil ||
			*got.ElapsedMS != wantElapsed {
			t.Errorf("incorrect elapsed time, want %d", wantElapsed)
		}

		if result.clockCalls != 2 {
			t.Errorf(
				"clock calls = %d, want 2",
				result.clockCalls,
			)
		}
	})

	t.Run("retained_handle_identity", func(t *testing.T) {
		result := collect(t)

		wantHandles := []syscall.Handle{
			handle, handle, handle,
		}

		if !reflect.DeepEqual(result.handles, wantHandles) {
			t.Errorf(
				"operation handles = %v, want %v",
				result.handles, wantHandles,
			)
		}

		wantTimeouts := []uint32{0, 0}

		if !reflect.DeepEqual(
			result.waitTimeouts, wantTimeouts,
		) {
			t.Errorf(
				"wait timeouts = %v, want %v",
				result.waitTimeouts, wantTimeouts,
			)
		}
	})

	t.Run("successful_resource_cleanup", func(t *testing.T) {
		result := collect(t)

		wantCalls := []string{
			"open",
			"wait",
			"snapshot",
			"times",
			"wait",
			"close",
		}

		if !reflect.DeepEqual(result.calls, wantCalls) {
			t.Errorf(
				"operation order = %v, want %v",
				result.calls, wantCalls,
			)
		}

		wantClosed := []syscall.Handle{handle}

		if !reflect.DeepEqual(result.closed, wantClosed) {
			t.Errorf(
				"closed handles = %v, want %v",
				result.closed, wantClosed,
			)
		}
	})
}
