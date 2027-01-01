package platform

import (
	"errors"
	"reflect"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestWindowsSnapshotCleanup(t *testing.T) {
	initial := time.Date(
		2026, 12, 29, 15, 0, 0, 0, time.UTC,
	)

	observed := initial.Add(time.Second)

	const pid = 4242
	const handle syscall.Handle = 123

	cleanupErr := errors.New("synthetic snapshot cleanup failure")
	retrievalErr := errors.New("synthetic enumeration failure")
	createErr := errors.New("synthetic snapshot creation failure")

	cases := []struct {
		name               string
		createFailure      bool
		enumerationFailure bool
		absent             bool
		cleanupFailure     bool
		wantOrder          []string
	}{
		{
			name:      "successful_presence",
			wantOrder: []string{"create", "first", "close"},
		},
		{
			name:           "presence_with_cleanup_failure",
			cleanupFailure: true,
			wantOrder:      []string{"create", "first", "close"},
		},
		{
			name:           "absence_with_cleanup_failure",
			absent:         true,
			cleanupFailure: true,
			wantOrder:      []string{"create", "first", "next", "close"},
		},
		{
			name:               "retrieval_and_cleanup_failure",
			enumerationFailure: true,
			cleanupFailure:     true,
			wantOrder:          []string{"create", "first", "close"},
		},
		{
			name:          "creation_failure_no_cleanup",
			createFailure: true,
			wantOrder:     []string{"create"},
		},
		{
			name:               "retrieval_failure",
			enumerationFailure: true,
			wantOrder:          []string{"create", "first", "close"},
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

			ops := windowsSnapshotOps{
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

				create: func(
					flags uint32,
					requestedPID uint32,
				) (syscall.Handle, error) {
					calls = append(calls, "create")

					if flags != syscall.TH32CS_SNAPPROCESS ||
						requestedPID != 0 {
						t.Fatal("unexpected snapshot arguments")
					}

					if tc.createFailure {
						return 0, createErr
					}

					return handle, nil
				},

				first: func(
					got syscall.Handle,
					entry *syscall.ProcessEntry32,
				) error {
					calls = append(calls, "first")
					checkHandle(got)

					if entry.Size != uint32(unsafe.Sizeof(*entry)) {
						t.Fatal("incorrect process entry size")
					}

					if tc.enumerationFailure {
						return retrievalErr
					}

					entry.ProcessID = uint32(pid)
					entry.ParentProcessID = 100

					copy(
						entry.ExeFile[:],
						syscall.StringToUTF16("synthetic.exe"),
					)

					if tc.absent {
						entry.ProcessID = uint32(pid + 1)
					}

					return nil
				},

				next: func(
					got syscall.Handle,
					entry *syscall.ProcessEntry32,
				) error {
					calls = append(calls, "next")
					checkHandle(got)

					return windowsErrorNoMoreFiles
				},

				close: func(got syscall.Handle) error {
					calls = append(calls, "close")
					checkHandle(got)

					if tc.cleanupFailure {
						return cleanupErr
					}

					return nil
				},
			}

			info, err := collectWindowsSnapshotWithOps(pid, ops)

			wantError := tc.createFailure ||
				tc.enumerationFailure ||
				tc.cleanupFailure

			if (err != nil) != wantError {
				t.Errorf("unexpected error: %v", err)
			}

			if errors.Is(err, cleanupErr) != tc.cleanupFailure {
				t.Error("cleanup cause mismatch")
			}

			if errors.Is(err, retrievalErr) != tc.enumerationFailure {
				t.Error("retrieval cause mismatch")
			}

			if errors.Is(err, createErr) != tc.createFailure {
				t.Error("creation cause mismatch")
			}

			var typed *windowsSnapshotCleanupError

			if errors.As(err, &typed) != tc.cleanupFailure {
				t.Error("typed cleanup classification mismatch")
			}

			// Only a direct typed error represents
			// successful retrieval with failed cleanup.
			_, cleanupOnly := err.(*windowsSnapshotCleanupError)

			wantCleanupOnly := tc.cleanupFailure &&
				!tc.enumerationFailure &&
				!tc.createFailure

			if cleanupOnly != wantCleanupOnly {
				t.Error("cleanup-only classification mismatch")
			}

			if info.PID != pid {
				t.Error("requested PID was not preserved")
			}

			wantTime := observed
			wantClockCalls := 2

			if tc.createFailure {
				wantTime = initial
				wantClockCalls = 1
			}

			if !info.ObservedAt.Equal(wantTime) ||
				info.ObservedAt.Location() != time.UTC {
				t.Error("unexpected observation timestamp")
			}

			if clockCalls != wantClockCalls {
				t.Error("unexpected clock call count")
			}

			switch {
			case tc.createFailure || tc.enumerationFailure:
				if info.Exists != nil ||
					info.Name != nil ||
					info.ParentPID != nil {
					t.Error("unverified metadata was retained")
				}

			case tc.absent:
				if info.Exists == nil || *info.Exists {
					t.Error("verified absence was not preserved")
				}

				if info.Name != nil || info.ParentPID != nil {
					t.Error("unexpected absent-process metadata")
				}

			default:
				if info.Exists == nil || !*info.Exists {
					t.Error("verified presence was not preserved")
				}

				if info.Name == nil || *info.Name != "synthetic.exe" {
					t.Error("verified name was not preserved")
				}

				if info.ParentPID == nil || *info.ParentPID != 100 {
					t.Error("verified parent was not preserved")
				}
			}

			if info.StartedAt != nil || info.ElapsedMS != nil {
				t.Error("snapshot invented timing information")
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
