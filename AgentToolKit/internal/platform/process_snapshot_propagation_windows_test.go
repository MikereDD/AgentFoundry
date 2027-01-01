package platform

import (
	"errors"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestWindowsSnapshotPropagation(t *testing.T) {
	initial := time.Date(
		2026, 12, 29, 15, 0, 0, 0, time.UTC,
	)

	snapshotAt := initial.Add(time.Second)
	observed := initial.Add(2 * time.Second)
	started := initial.Add(-10 * time.Second)

	const pid = 4242
	const handle syscall.Handle = 123

	present := true
	absent := false
	name := "synthetic.exe"
	parent := 100

	openErr := syscall.ERROR_ACCESS_DENIED
	cleanupErr := errors.New("synthetic snapshot cleanup failure")
	retrievalErr := errors.New("synthetic snapshot retrieval failure")
	timingErr := errors.New("synthetic timing failure")

	cleanup := &windowsSnapshotCleanupError{
		cause: cleanupErr,
	}

	combined := errors.Join(retrievalErr, cleanup)

	cases := []struct {
		name          string
		fallback      bool
		absent        bool
		mismatch      bool
		timingFailure bool
		snapshotErr   error
		wantData      string
		wantCauses    []error
		wantMessage   string
		wantOrder     []string
	}{
		{
			name:        "retained_cleanup_only",
			snapshotErr: cleanup,
			wantData:    "complete",
			wantCauses:  []error{cleanupErr},
			wantOrder: []string{
				"open", "wait", "snapshot", "times", "wait", "close",
			},
		},
		{
			name:        "fallback_presence_cleanup_only",
			fallback:    true,
			snapshotErr: cleanup,
			wantData:    "present",
			wantCauses:  []error{openErr, cleanupErr},
			wantOrder:   []string{"open", "snapshot"},
		},
		{
			name:        "fallback_absence_cleanup_only",
			fallback:    true,
			absent:      true,
			snapshotErr: cleanup,
			wantData:    "absent",
			wantCauses:  []error{cleanupErr},
			wantOrder:   []string{"open", "snapshot"},
		},
		{
			name:        "retrieval_and_cleanup_failure",
			snapshotErr: combined,
			wantData:    "unknown",
			wantCauses:  []error{retrievalErr, cleanupErr},
			wantOrder: []string{
				"open", "wait", "snapshot", "close",
			},
		},
		{
			name:        "fallback_open_and_retrieval_failure",
			fallback:    true,
			snapshotErr: retrievalErr,
			wantData:    "unknown",
			wantCauses:  []error{openErr, retrievalErr},
			wantOrder:   []string{"open", "snapshot"},
		},
		{
			name:        "cleanup_only_pid_mismatch",
			mismatch:    true,
			snapshotErr: cleanup,
			wantData:    "unknown",
			wantCauses:  []error{cleanupErr},
			wantMessage: "snapshot PID mismatch",
			wantOrder: []string{
				"open", "wait", "snapshot", "close",
			},
		},
		{
			name:          "cleanup_followed_by_timing_failure",
			timingFailure: true,
			snapshotErr:   cleanup,
			wantData:      "unknown",
			wantCauses:    []error{cleanupErr, timingErr},
			wantOrder: []string{
				"open", "wait", "snapshot", "times", "close",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			clockCalls := 0

			checkHandle := func(got syscall.Handle) {
				t.Helper()

				if got != handle {
					t.Fatalf("unexpected handle: %v", got)
				}
			}

			snapshot := ProcessInfo{
				ObservedAt: snapshotAt,
				PID:        pid,
				Exists:     &present,
				Name:       &name,
				ParentPID:  &parent,
			}

			if tc.absent {
				snapshot.Exists = &absent
				snapshot.Name = nil
				snapshot.ParentPID = nil
			}

			if tc.mismatch {
				snapshot.PID = pid + 1
			}

			ops := windowsProcessOps{
				now: func() time.Time {
					clockCalls++

					switch clockCalls {
					case 1:
						return initial
					case 2:
						return observed
					default:
						t.Fatal("unexpected clock call")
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

					if tc.fallback {
						return 0, openErr
					}

					return handle, nil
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

					return snapshot, tc.snapshotErr
				},

				getProcessTimes: func(
					got syscall.Handle,
					creation *syscall.Filetime,
					exit *syscall.Filetime,
					kernel *syscall.Filetime,
					user *syscall.Filetime,
				) error {
					calls = append(calls, "times")
					checkHandle(got)

					if tc.timingFailure {
						return timingErr
					}

					*creation = syscall.NsecToFiletime(
						started.UnixNano(),
					)

					*exit = syscall.Filetime{}
					*kernel = syscall.Filetime{}
					*user = syscall.Filetime{}

					return nil
				},

				closeHandle: func(got syscall.Handle) error {
					calls = append(calls, "close")
					checkHandle(got)
					return nil
				},
			}

			info, err := collectWindowsProcessWithOps(pid, ops)

			if err == nil {
				t.Error("ERROR_REQUIRED: expected collection error")
			}

			for _, cause := range tc.wantCauses {
				if !errors.Is(err, cause) {
					t.Errorf("CAUSE_LOST: %v", cause)
				}
			}

			if tc.wantMessage != "" &&
				(err == nil ||
					!strings.Contains(err.Error(), tc.wantMessage)) {
				t.Errorf(
					"MESSAGE_MISSING: %q; got %v",
					tc.wantMessage, err,
				)
			}

			if info.PID != pid {
				t.Errorf("PID_MISMATCH: got %d", info.PID)
			}

			wantTime := initial
			wantClockCalls := 1

			switch tc.wantData {
			case "complete", "present":
				wantTime = snapshotAt

				if info.Exists == nil || !*info.Exists ||
					info.Name == nil || *info.Name != name ||
					info.ParentPID == nil || *info.ParentPID != parent {
					t.Error("PRESENCE_LOST: verified metadata unavailable")
				}

				if tc.wantData == "complete" {
					wantTime = observed
					wantClockCalls = 2

					if info.StartedAt == nil ||
						!info.StartedAt.Equal(started) ||
						info.ElapsedMS == nil ||
						*info.ElapsedMS != 12000 {
						t.Error("TIMING_LOST: complete observation required")
					}
				}

			case "absent":
				wantTime = snapshotAt

				if info.Exists == nil || *info.Exists {
					t.Error("ABSENCE_LOST: verified absence unavailable")
				}

				if info.Name != nil || info.ParentPID != nil {
					t.Error("UNVERIFIED_METADATA: absent process")
				}

			case "unknown":
				if info.Exists != nil ||
					info.Name != nil ||
					info.ParentPID != nil {
					t.Error("UNVERIFIED_METADATA: invalid observation")
				}

			default:
				t.Fatal("invalid test expectation")
			}

			if tc.wantData != "complete" &&
				(info.StartedAt != nil || info.ElapsedMS != nil) {
				t.Error("UNVERIFIED_TIMING: unexpected timing data")
			}

			if !info.ObservedAt.Equal(wantTime) ||
				info.ObservedAt.Location() != time.UTC {
				t.Error("TIMESTAMP_MISMATCH: incorrect observation time")
			}

			if clockCalls != wantClockCalls {
				t.Error("CLOCK_MISMATCH: incorrect clock call count")
			}

			if !reflect.DeepEqual(calls, tc.wantOrder) {
				t.Errorf(
					"ORDER_MISMATCH: got %v, want %v",
					calls, tc.wantOrder,
				)
			}
		})
	}
}
