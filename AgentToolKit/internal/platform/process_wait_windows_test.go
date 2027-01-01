package platform

import (
	"errors"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestWindowsProcessWaitFailures(t *testing.T) {
	observed := time.Date(
		2026, 12, 28, 12, 0, 0, 0, time.UTC,
	)

	started := observed.Add(-10 * time.Second)

	const pid = 4242
	const handle syscall.Handle = 123

	present := true
	name := "synthetic.exe"
	parent := 100

	waitFailure := errors.New("synthetic wait failure")

	type waitResult struct {
		state uint32
		err   error
	}

	running := waitResult{
		state: syscall.WAIT_TIMEOUT,
	}

	terminated := waitResult{
		state: syscall.WAIT_OBJECT_0,
	}

	failed := waitResult{
		state: syscall.WAIT_FAILED,
		err:   waitFailure,
	}

	unexpected := waitResult{
		state: 999,
	}

	initialOrder := []string{
		"open", "wait", "close",
	}

	finalOrder := []string{
		"open", "wait", "snapshot",
		"times", "wait", "close",
	}

	cases := []struct {
		name      string
		waits     []waitResult
		wantOrder []string
		wantError string
		wantCause error
	}{
		{
			name:      "initial_wait_failure",
			waits:     []waitResult{failed},
			wantOrder: initialOrder,
			wantError: "query process state",
			wantCause: waitFailure,
		},
		{
			name:      "initial_process_terminated",
			waits:     []waitResult{terminated},
			wantOrder: initialOrder,
			wantError: "process has terminated",
		},
		{
			name:      "initial_unexpected_wait_state",
			waits:     []waitResult{unexpected},
			wantOrder: initialOrder,
			wantError: "unexpected process wait state",
		},
		{
			name:      "final_wait_failure",
			waits:     []waitResult{running, failed},
			wantOrder: finalOrder,
			wantError: "query process state",
			wantCause: waitFailure,
		},
		{
			name:      "process_terminated_during_collection",
			waits:     []waitResult{running, terminated},
			wantOrder: finalOrder,
			wantError: "process has terminated",
		},
		{
			name:      "final_unexpected_wait_state",
			waits:     []waitResult{running, unexpected},
			wantOrder: finalOrder,
			wantError: "unexpected process wait state",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			waitIndex := 0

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
					return observed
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

					if waitIndex >= len(tc.waits) {
						t.Fatal("unexpected additional wait")
					}

					result := tc.waits[waitIndex]
					waitIndex++

					return result.state, result.err
				},

				snapshot: func(
					requestedPID int,
				) (ProcessInfo, error) {
					calls = append(calls, "snapshot")

					if requestedPID != pid {
						t.Fatal("unexpected snapshot PID")
					}

					return ProcessInfo{
						ObservedAt: observed,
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

					*creationTime = syscall.NsecToFiletime(
						started.UnixNano(),
					)

					*exitTime = syscall.Filetime{}
					*kernelTime = syscall.Filetime{}
					*userTime = syscall.Filetime{}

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
				t.Error("underlying error cause was lost")
			}

			if got.PID != pid {
				t.Errorf(
					"PID = %d, want %d",
					got.PID, pid,
				)
			}

			if !got.ObservedAt.Equal(observed) {
				t.Error("unexpected observation timestamp")
			}

			if got.Exists != nil ||
				got.Name != nil ||
				got.ParentPID != nil ||
				got.StartedAt != nil ||
				got.ElapsedMS != nil {
				t.Error("unverified observations were retained")
			}

			if waitIndex != len(tc.waits) {
				t.Errorf(
					"wait calls = %d, want %d",
					waitIndex, len(tc.waits),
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
