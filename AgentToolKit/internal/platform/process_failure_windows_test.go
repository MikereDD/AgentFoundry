package platform

import (
	"errors"
	"syscall"
	"testing"
	"time"
)

func TestWindowsProcessAccessFailures(t *testing.T) {
	observed := time.Date(
		2026, 12, 28, 12, 0, 0, 0, time.UTC,
	)

	const pid = 4242

	present := true
	absent := false
	name := "synthetic.exe"
	parent := 100

	snapshotFailure := errors.New("synthetic snapshot failure")

	cases := []struct {
		name         string
		pid          int
		snapshot     ProcessInfo
		snapshotErr  error
		wantExists   *bool
		wantError    bool
		wantOpen     int
		wantSnapshot int
	}{
		{
			name: "access_denied_confirmed_absence",
			pid:  pid,
			snapshot: ProcessInfo{
				ObservedAt: observed,
				PID:        pid,
				Exists:     &absent,
			},
			wantExists:   &absent,
			wantOpen:     1,
			wantSnapshot: 1,
		},
		{
			name: "access_denied_confirmed_presence",
			pid:  pid,
			snapshot: ProcessInfo{
				ObservedAt: observed,
				PID:        pid,
				Exists:     &present,
				Name:       &name,
				ParentPID:  &parent,
			},
			wantExists:   &present,
			wantError:    true,
			wantOpen:     1,
			wantSnapshot: 1,
		},
		{
			name:         "access_denied_snapshot_failure",
			pid:          pid,
			snapshotErr:  snapshotFailure,
			wantError:    true,
			wantOpen:     1,
			wantSnapshot: 1,
		},
		{
			name:      "invalid_pid_no_native_operations",
			pid:       0,
			wantError: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			openCalls := 0
			snapshotCalls := 0

			ops := windowsProcessOps{
				now: func() time.Time {
					return observed
				},

				openProcess: func(
					access uint32,
					inherit bool,
					requestedPID uint32,
				) (syscall.Handle, error) {
					openCalls++

					wantAccess :=
						windowsProcessQueryLimitedInformation |
							syscall.SYNCHRONIZE

					if access != wantAccess {
						t.Fatalf(
							"access = %#x, want %#x",
							access, wantAccess,
						)
					}

					if inherit {
						t.Fatal("unexpected handle inheritance")
					}

					if requestedPID != uint32(tc.pid) {
						t.Fatalf(
							"requested PID = %d, want %d",
							requestedPID, tc.pid,
						)
					}

					return 0, syscall.ERROR_ACCESS_DENIED
				},

				snapshot: func(
					requestedPID int,
				) (ProcessInfo, error) {
					snapshotCalls++

					if requestedPID != tc.pid {
						t.Fatalf(
							"snapshot PID = %d, want %d",
							requestedPID, tc.pid,
						)
					}

					return tc.snapshot, tc.snapshotErr
				},

				closeHandle: func(
					syscall.Handle,
				) error {
					t.Fatal("close called without acquired handle")
					return nil
				},

				waitForSingleObject: func(
					syscall.Handle, uint32,
				) (uint32, error) {
					t.Fatal("wait called without acquired handle")
					return 0, nil
				},

				getProcessTimes: func(
					syscall.Handle,
					*syscall.Filetime,
					*syscall.Filetime,
					*syscall.Filetime,
					*syscall.Filetime,
				) error {
					t.Fatal("timing called without acquired handle")
					return nil
				},
			}

			got, err := collectWindowsProcessWithOps(
				tc.pid, ops,
			)

			if (err != nil) != tc.wantError {
				t.Fatalf(
					"error = %v, wantError = %v",
					err, tc.wantError,
				)
			}

			if got.PID != tc.pid {
				t.Errorf(
					"PID = %d, want %d",
					got.PID, tc.pid,
				)
			}

			if !got.ObservedAt.Equal(observed) {
				t.Errorf(
					"unexpected timestamp: %v",
					got.ObservedAt,
				)
			}

			if tc.wantExists == nil {
				if got.Exists != nil {
					t.Error("existence must remain unknown")
				}
			} else if got.Exists == nil ||
				*got.Exists != *tc.wantExists {
				t.Errorf(
					"existence does not match expected value %v",
					*tc.wantExists,
				)
			}

			if got.StartedAt != nil || got.ElapsedMS != nil {
				t.Error("uncollected timing must remain unknown")
			}

			if tc.wantExists != nil && *tc.wantExists {
				if got.Name == nil || *got.Name != name {
					t.Error("snapshot name was not preserved")
				}

				if got.ParentPID == nil ||
					*got.ParentPID != parent {
					t.Error("snapshot parent PID was not preserved")
				}
			} else {
				if got.Name != nil || got.ParentPID != nil {
					t.Error("unexpected process metadata")
				}
			}

			if openCalls != tc.wantOpen {
				t.Errorf(
					"open calls = %d, want %d",
					openCalls, tc.wantOpen,
				)
			}

			if snapshotCalls != tc.wantSnapshot {
				t.Errorf(
					"snapshot calls = %d, want %d",
					snapshotCalls, tc.wantSnapshot,
				)
			}
		})
	}
}
