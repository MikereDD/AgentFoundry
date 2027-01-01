package platform

import (
	"errors"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestWindowsProcessIdentity(t *testing.T) {
	const requestedPID = 4242
	const foreignPID = 4343
	const handle syscall.Handle = 123

	initial := time.Date(
		2026, 12, 29, 15, 0, 0, 0, time.UTC,
	)

	started := initial.Add(-10 * time.Second)

	cases := []struct {
		name       string
		openDenied bool
		existence  string
		wantCalls  []string
	}{
		{
			name: "retained_handle_pid_mismatch",
			wantCalls: []string{
				"open", "wait", "snapshot", "close",
			},
		},
		{
			name:       "fallback_pid_mismatch",
			openDenied: true,
			wantCalls: []string{
				"open", "snapshot",
			},
		},
		{
			name:       "fallback_absence_pid_mismatch",
			openDenied: true,
			existence:  "absent",
			wantCalls: []string{
				"open", "snapshot",
			},
		},
		{
			name:       "fallback_unknown_pid_mismatch",
			openDenied: true,
			existence:  "unknown",
			wantCalls: []string{
				"open", "snapshot",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string

			exists := true
			var existence *bool = &exists

			switch tc.existence {
			case "absent":
				exists = false
			case "unknown":
				existence = nil
			}
			name := "foreign.exe"
			parent := 999

			ops := windowsProcessOps{
				now: func() time.Time {
					return initial
				},

				openProcess: func(
					access uint32,
					inherit bool,
					pid uint32,
				) (syscall.Handle, error) {
					calls = append(calls, "open")

					if pid != uint32(requestedPID) ||
						inherit ||
						access != windowsProcessQueryLimitedInformation|
							syscall.SYNCHRONIZE {
						t.Fatal("unexpected open arguments")
					}

					if tc.openDenied {
						return 0, syscall.ERROR_ACCESS_DENIED
					}

					return handle, nil
				},

				closeHandle: func(
					got syscall.Handle,
				) error {
					calls = append(calls, "close")

					if got != handle {
						t.Error("incorrect handle closed")
					}

					return nil
				},

				waitForSingleObject: func(
					got syscall.Handle,
					timeout uint32,
				) (uint32, error) {
					calls = append(calls, "wait")

					if got != handle || timeout != 0 {
						t.Fatal("unexpected wait arguments")
					}

					return syscall.WAIT_TIMEOUT, nil
				},

				snapshot: func(
					pid int,
				) (ProcessInfo, error) {
					calls = append(calls, "snapshot")

					if pid != requestedPID {
						t.Fatal("incorrect snapshot request")
					}

					return ProcessInfo{
						ObservedAt: initial,
						PID:        foreignPID,
						Exists:     existence,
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

			got, err := collectWindowsProcessWithOps(
				requestedPID, ops,
			)

			if err == nil ||
				!strings.Contains(err.Error(), "snapshot PID mismatch") {
				t.Errorf(
					"IDENTITY_ERROR: expected snapshot PID mismatch, got %v",
					err,
				)
			}

			if tc.openDenied &&
				!errors.Is(err, syscall.ERROR_ACCESS_DENIED) {
				t.Errorf(
					"IDENTITY_CAUSE: access-denied cause not preserved: %v",
					err,
				)
			}

			if got.PID != requestedPID {
				t.Errorf(
					"IDENTITY_PID: got %d, want %d",
					got.PID, requestedPID,
				)
			}

			if got.Exists != nil ||
				got.Name != nil ||
				got.ParentPID != nil ||
				got.StartedAt != nil ||
				got.ElapsedMS != nil {
				t.Error(
					"IDENTITY_METADATA: inconsistent observation was not discarded",
				)
			}

			if !got.ObservedAt.Equal(initial) {
				t.Error("incorrect unknown observation timestamp")
			}

			if !reflect.DeepEqual(calls, tc.wantCalls) {
				t.Errorf(
					"IDENTITY_ORDER: got %v, want %v",
					calls, tc.wantCalls,
				)
			}
		})
	}
}
