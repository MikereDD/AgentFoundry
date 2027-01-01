package platform

import (
	"errors"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestWindowsProcessSnapshotFailures(t *testing.T) {
	initial := time.Date(
		2026, 12, 29, 12, 0, 0, 0, time.UTC,
	)

	snapshotAt := initial.Add(time.Second)

	const pid = 4242
	const handle syscall.Handle = 123

	present := true
	absent := false
	name := "synthetic.exe"
	parent := 100

	snapshotFailure := errors.New("synthetic snapshot failure")

	wantOrder := []string{
		"open", "wait", "snapshot", "close",
	}

	cases := []struct {
		name        string
		snapshot    ProcessInfo
		snapshotErr error
		wantError   string
		wantCause   error
	}{
		{
			name: "snapshot_retrieval_failure",
			snapshot: ProcessInfo{
				ObservedAt: snapshotAt,
				PID:        pid,
				Exists:     &present,
				Name:       &name,
				ParentPID:  &parent,
			},
			snapshotErr: snapshotFailure,
			wantError:   "synthetic snapshot failure",
			wantCause:   snapshotFailure,
		},
		{
			name: "snapshot_confirms_absence",
			snapshot: ProcessInfo{
				ObservedAt: snapshotAt,
				PID:        pid,
				Exists:     &absent,
			},
			wantError: "process snapshot inconsistent with retained handle",
		},
		{
			name: "snapshot_existence_unknown",
			snapshot: ProcessInfo{
				ObservedAt: snapshotAt,
				PID:        pid,
				Name:       &name,
				ParentPID:  &parent,
			},
			wantError: "process snapshot inconsistent with retained handle",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			clockCalls := 0

			checkHandle := func(got syscall.Handle) {
				t.Helper()

				if got != handle {
					t.Fatalf(
						"handle = %v, want %v",
						got, handle,
					)
				}
			}

			ops := windowsProcessOps{
				now: func() time.Time {
					clockCalls++
					return initial
				},

				openProcess: func(
					access uint32,
					inherit bool,
					requestedPID uint32,
				) (syscall.Handle, error) {
					calls = append(calls, "open")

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
					calls = append(calls, "close")
					checkHandle(got)
					return nil
				},

				waitForSingleObject: func(
					got syscall.Handle,
					milliseconds uint32,
				) (uint32, error) {
					calls = append(calls, "wait")
					checkHandle(got)

					if milliseconds != 0 {
						t.Fatal("process wait must be nonblocking")
					}

					return syscall.WAIT_TIMEOUT, nil
				},

				snapshot: func(
					requestedPID int,
				) (ProcessInfo, error) {
					calls = append(calls, "snapshot")

					if requestedPID != pid {
						t.Fatal("unexpected snapshot PID")
					}

					return tc.snapshot, tc.snapshotErr
				},

				getProcessTimes: func(
					syscall.Handle,
					*syscall.Filetime,
					*syscall.Filetime,
					*syscall.Filetime,
					*syscall.Filetime,
				) error {
					calls = append(calls, "times")
					t.Fatal("timing retrieval after invalid snapshot")
					return nil
				},
			}

			got, err := collectWindowsProcessWithOps(
				pid, ops,
			)

			if err == nil {
				t.Fatal("expected collection error")
			}

			if !strings.Contains(
				err.Error(), tc.wantError,
			) {
				t.Errorf(
					"error = %q, want substring %q",
					err.Error(), tc.wantError,
				)
			}

			if tc.wantCause != nil &&
				!errors.Is(err, tc.wantCause) {
				t.Error("underlying snapshot error was lost")
			}

			if got.PID != pid {
				t.Errorf(
					"PID = %d, want %d",
					got.PID, pid,
				)
			}

			if !got.ObservedAt.Equal(initial) {
				t.Error("unexpected observation timestamp")
			}

			if got.Exists != nil ||
				got.Name != nil ||
				got.ParentPID != nil ||
				got.StartedAt != nil ||
				got.ElapsedMS != nil {
				t.Error("unverified observations were retained")
			}

			if clockCalls != 1 {
				t.Errorf(
					"clock calls = %d, want 1",
					clockCalls,
				)
			}

			if !reflect.DeepEqual(calls, wantOrder) {
				t.Errorf(
					"operation order = %v, want %v",
					calls, wantOrder,
				)
			}
		})
	}
}
