package platform

import (
	"errors"
	"syscall"
	"testing"
	"time"
)

func TestC03WindowsUTF16NameBoundary(t *testing.T) {
	initial := time.Date(2026, 12, 29, 15, 0, 0, 0, time.UTC)
	observed := initial.Add(time.Second)
	started := initial.Add(-10 * time.Second)
	const pid = 4242
	const snapHandle syscall.Handle = 123
	const procHandle syscall.Handle = 456

	cases := []struct {
		label   string
		units   []uint16
		valid   bool
		wantStr string
	}{
		{
			label: "unpaired_high_surrogate",
			units: []uint16{'i', 'd', '-', 0xD800, 0},
			valid: false,
		},
		{
			label: "unpaired_low_surrogate",
			units: []uint16{'i', 'd', '-', 0xDC00, 0},
			valid: false,
		},
		{
			label:   "literal_fffd",
			units:   []uint16{'i', 'd', '-', 0xFFFD, 0},
			valid:   true,
			wantStr: "id-\ufffd",
		},
		{
			label:   "valid_surrogate_pair",
			units:   []uint16{'i', 'd', '-', 0xD83D, 0xDE00, 0},
			valid:   true,
			wantStr: "id-😀",
		},
		{
			label:   "unicode_bmp",
			units:   syscall.StringToUTF16("id-Ω日本"),
			valid:   true,
			wantStr: "id-Ω日本",
		},
	}

	for _, tc := range cases {
		for _, cleanup := range []bool{false, true} {
			t.Run(tc.label, func(t *testing.T) {
				cleanupErr := errors.New("synthetic snapshot close failure")
				clockCalls := 0
				snapOps := windowsSnapshotOps{
					now: func() time.Time {
						clockCalls++
						if clockCalls == 1 {
							return initial
						}
						return observed
					},
					create: func(uint32, uint32) (syscall.Handle, error) {
						return snapHandle, nil
					},
					first: func(_ syscall.Handle, entry *syscall.ProcessEntry32) error {
						entry.ProcessID = pid
						entry.ParentProcessID = 100
						copy(entry.ExeFile[:], tc.units)
						return nil
					},
					next: func(syscall.Handle, *syscall.ProcessEntry32) error {
						return windowsErrorNoMoreFiles
					},
					close: func(syscall.Handle) error {
						if cleanup {
							return cleanupErr
						}
						return nil
					},
				}

				info, err := collectWindowsSnapshotWithOps(pid, snapOps)
				if tc.valid {
					if info.Name == nil || *info.Name != tc.wantStr {
						t.Fatalf("valid UTF-16 name changed: got=%v want=%q", info.Name, tc.wantStr)
					}
					if errors.Is(err, ErrProcessNameRepresentation) {
						t.Fatalf("unexpected representation error for valid UTF-16: %v", err)
					}
					if !cleanup && err != nil {
						t.Fatalf("unexpected error: %v", err)
					}
				} else {
					if info.Name != nil || !errors.Is(err, ErrProcessNameRepresentation) {
						t.Fatalf("unpaired surrogate not isolated: info=%+v err=%v", info, err)
					}
				}
				if cleanup && !errors.Is(err, cleanupErr) {
					t.Fatalf("cleanup error lost: %v", err)
				}
				if info.PID != pid || info.Exists == nil || !*info.Exists || info.ParentPID == nil || *info.ParentPID != 100 {
					t.Fatalf("independent snapshot observations lost: %+v", info)
				}

				// Verify collectWindowsProcessWithOps preserves snapshot and joins errors.
				ft := syscall.NsecToFiletime(started.UnixNano())
				procClock := 0
				procOps := windowsProcessOps{
					now: func() time.Time {
						procClock++
						if procClock == 1 {
							return initial
						}
						return observed
					},
					openProcess: func(uint32, bool, uint32) (syscall.Handle, error) {
						return procHandle, nil
					},
					waitForSingleObject: func(syscall.Handle, uint32) (uint32, error) {
						return syscall.WAIT_TIMEOUT, nil
					},
					getProcessTimes: func(_ syscall.Handle, creation, _, _, _ *syscall.Filetime) error {
						*creation = ft
						return nil
					},
					closeHandle: func(syscall.Handle) error {
						return nil
					},
					snapshot: func(targetPID int) (ProcessInfo, error) {
						clockCalls = 0
						return collectWindowsSnapshotWithOps(targetPID, snapOps)
					},
				}

				fullInfo, fullErr := collectWindowsProcessWithOps(pid, procOps)
				if tc.valid {
					if fullInfo.Name == nil || *fullInfo.Name != tc.wantStr {
						t.Fatalf("process valid name changed: %+v", fullInfo)
					}
					if !cleanup && fullErr != nil {
						t.Fatalf("unexpected process error: %v", fullErr)
					}
				} else {
					if fullInfo.Name != nil || !errors.Is(fullErr, ErrProcessNameRepresentation) {
						t.Fatalf("process collector did not preserve name representation loss: info=%+v err=%v", fullInfo, fullErr)
					}
				}
				if cleanup && !errors.Is(fullErr, cleanupErr) {
					t.Fatalf("process collector lost cleanup error: %v", fullErr)
				}
				if fullInfo.PID != pid || fullInfo.Exists == nil || !*fullInfo.Exists || fullInfo.ParentPID == nil || *fullInfo.ParentPID != 100 || fullInfo.StartedAt == nil || !fullInfo.StartedAt.Equal(started) || fullInfo.ElapsedMS == nil {
					t.Fatalf("process collector lost independent observations: %+v", fullInfo)
				}
			})
		}
	}
}
