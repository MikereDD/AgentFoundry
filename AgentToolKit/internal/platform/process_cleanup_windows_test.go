package platform

import (
	"errors"
	"reflect"
	"syscall"
	"testing"
	"time"
)

func TestWindowsProcessCleanup(t *testing.T) {
	const pid = 4242
	const handle syscall.Handle = 123

	initial := time.Date(
		2026, 12, 29, 15, 0, 0, 0, time.UTC,
	)

	started := initial.Add(-10 * time.Second)

	cleanupErr := errors.New("synthetic close failure")
	collectionErr := errors.New("synthetic wait failure")

	cases := []struct {
		name            string
		collectionFails bool
		wantCalls       []string
	}{
		{
			name: "successful_collection_close_failure",
			wantCalls: []string{
				"open", "wait", "snapshot",
				"times", "wait", "close",
			},
		},
		{
			name:            "collection_and_close_failure",
			collectionFails: true,
			wantCalls: []string{
				"open", "wait", "close",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			closeCount := 0

			exists := true
			name := "synthetic.exe"
			parent := 100

			ops := windowsProcessOps{
				now: func() time.Time {
					return initial
				},

				openProcess: func(
					access uint32,
					inherit bool,
					requestedPID uint32,
				) (syscall.Handle, error) {
					calls = append(calls, "open")

					if requestedPID != uint32(pid) ||
						inherit ||
						access != windowsProcessQueryLimitedInformation|
							syscall.SYNCHRONIZE {
						t.Fatal("unexpected open arguments")
					}

					return handle, nil
				},

				closeHandle: func(
					got syscall.Handle,
				) error {
					calls = append(calls, "close")
					closeCount++

					if got != handle {
						t.Error("incorrect handle closed")
					}

					return cleanupErr
				},

				waitForSingleObject: func(
					got syscall.Handle,
					timeout uint32,
				) (uint32, error) {
					calls = append(calls, "wait")

					if got != handle || timeout != 0 {
						t.Fatal("unexpected wait arguments")
					}

					if tc.collectionFails {
						return syscall.WAIT_FAILED, collectionErr
					}

					return syscall.WAIT_TIMEOUT, nil
				},

				snapshot: func(
					requestedPID int,
				) (ProcessInfo, error) {
					calls = append(calls, "snapshot")

					if requestedPID != pid {
						t.Fatal("incorrect snapshot request")
					}

					return ProcessInfo{
						ObservedAt: initial,
						PID:        pid,
						Exists:     &exists,
						Name:       &name,
						ParentPID:  &parent,
					}, nil
				},

				getProcessTimes: func(
					got syscall.Handle,
					creation *syscall.Filetime,
					exit *syscall.Filetime,
					kernel *syscall.Filetime,
					user *syscall.Filetime,
				) error {
					calls = append(calls, "times")

					if got != handle {
						t.Fatal("incorrect timing handle")
					}

					*creation = syscall.NsecToFiletime(
						started.UnixNano(),
					)

					return nil
				},
			}

			got, err := collectWindowsProcessWithOps(pid, ops)

			if !errors.Is(err, cleanupErr) {
				t.Errorf(
					"CLEANUP_CAUSE: cleanup error not preserved: %v",
					err,
				)
			}

			if got.PID != pid {
				t.Errorf("PID = %d, want %d", got.PID, pid)
			}

			if !got.ObservedAt.Equal(initial) {
				t.Error("incorrect observation timestamp")
			}

			if tc.collectionFails {
				if !errors.Is(err, collectionErr) {
					t.Error("original collection error not preserved")
				}

				if got.Exists != nil ||
					got.Name != nil ||
					got.ParentPID != nil ||
					got.StartedAt != nil ||
					got.ElapsedMS != nil {
					t.Error("failed observation must remain unknown")
				}
			} else {
				if got.Exists == nil || !*got.Exists {
					t.Error("valid existence observation lost")
				}

				if got.Name == nil || *got.Name != name {
					t.Error("valid process name lost")
				}

				if got.ParentPID == nil ||
					*got.ParentPID != parent {
					t.Error("valid parent PID lost")
				}

				if got.StartedAt == nil ||
					!got.StartedAt.Equal(started) {
					t.Error("valid creation timestamp lost")
				}

				if got.ElapsedMS == nil ||
					*got.ElapsedMS != 10000 {
					t.Error("valid elapsed time lost")
				}
			}

			if closeCount != 1 {
				t.Errorf(
					"close attempts = %d, want 1",
					closeCount,
				)
			}

			if !reflect.DeepEqual(calls, tc.wantCalls) {
				t.Errorf(
					"operation order = %v, want %v",
					calls, tc.wantCalls,
				)
			}
		})
	}
}
