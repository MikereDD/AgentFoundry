package platform

import (
	"errors"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestWindowsProcessTimingFailures(t *testing.T) {
	initial := time.Date(
		2026, 12, 29, 12, 0, 0, 0, time.UTC,
	)

	snapshotAt := initial.Add(time.Second)
	finalAt := initial.Add(2 * time.Second)
	validStart := initial.Add(-10 * time.Second)

	const pid = 4242
	const handle syscall.Handle = 123

	present := true
	name := "synthetic.exe"
	parent := 100

	timingFailure := errors.New("synthetic timing failure")

	earlyOrder := []string{
		"open", "wait", "snapshot", "times", "close",
	}

	lateOrder := []string{
		"open", "wait", "snapshot", "times", "wait", "close",
	}

	cases := []struct {
		name       string
		creation   syscall.Filetime
		timingErr  error
		finalTime  time.Time
		wantError  string
		wantCause  error
		wantOrder  []string
		wantClocks int
	}{
		{
			name: "native_timing_failure",
			creation: syscall.NsecToFiletime(
				validStart.UnixNano(),
			),
			timingErr:  timingFailure,
			finalTime:  finalAt,
			wantError:  "retrieve process times",
			wantCause:  timingFailure,
			wantOrder:  earlyOrder,
			wantClocks: 1,
		},
		{
			name:       "zero_creation_timestamp",
			creation:   syscall.Filetime{},
			finalTime:  finalAt,
			wantError:  "process creation time unavailable",
			wantOrder:  earlyOrder,
			wantClocks: 1,
		},
		{
			name: "creation_after_snapshot",
			creation: syscall.NsecToFiletime(
				snapshotAt.Add(500 * time.Millisecond).UnixNano(),
			),
			finalTime:  finalAt,
			wantError:  "process creation time inconsistent",
			wantOrder:  lateOrder,
			wantClocks: 2,
		},
		{
			name: "creation_after_final_observation",
			creation: syscall.NsecToFiletime(
				validStart.UnixNano(),
			),
			finalTime:  validStart.Add(-time.Second),
			wantError:  "process creation time inconsistent",
			wantOrder:  lateOrder,
			wantClocks: 2,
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

					switch clockCalls {
					case 1:
						return initial
					case 2:
						return tc.finalTime
					default:
						t.Fatal("unexpected clock observation")
						return time.Time{}
					}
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

					return ProcessInfo{
						ObservedAt: snapshotAt,
						PID:        pid,
						Exists:     &present,
						Name:       &name,
						ParentPID:  &parent,
					}, nil
				},

				getProcessTimes: func(
					got syscall.Handle,
					creationTime,
					exitTime,
					kernelTime,
					userTime *syscall.Filetime,
				) error {
					calls = append(calls, "times")
					checkHandle(got)

					*creationTime = tc.creation
					*exitTime = syscall.Filetime{}
					*kernelTime = syscall.Filetime{}
					*userTime = syscall.Filetime{}

					return tc.timingErr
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
				t.Error("underlying timing error was lost")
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

			if clockCalls != tc.wantClocks {
				t.Errorf(
					"clock calls = %d, want %d",
					clockCalls, tc.wantClocks,
				)
			}

			if !reflect.DeepEqual(calls, tc.wantOrder) {
				t.Errorf(
					"operation order = %v, want %v",
					calls, tc.wantOrder,
				)
			}
		})
	}
}
