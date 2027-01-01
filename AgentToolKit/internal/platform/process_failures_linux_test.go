package platform

import (
	"errors"
	"strings"
	"syscall"
	"testing"
	"time"
)

func assertLinuxUnknown(
	t *testing.T,
	f *linuxCollectorFixture,
	info ProcessInfo,
) {
	t.Helper()

	if info.PID != f.pid {
		t.Fatalf("PID got %d; want %d", info.PID, f.pid)
	}

	if info.Exists != nil ||
		info.ParentPID != nil ||
		info.Name != nil ||
		info.StartedAt != nil ||
		info.ElapsedMS != nil {
		t.Fatalf("unexpected metadata in unknown observation: %+v", info)
	}

	if !info.ObservedAt.Equal(f.initial) ||
		info.ObservedAt.Location() != time.UTC {
		t.Fatal("incorrect unknown observation timestamp")
	}
}

func assertLinuxPartial(
	t *testing.T,
	f *linuxCollectorFixture,
	info ProcessInfo,
) {
	t.Helper()

	if info.PID != f.pid ||
		info.Exists == nil ||
		!*info.Exists {
		t.Fatal("confirmed process identity not preserved")
	}

	if info.ParentPID == nil || *info.ParentPID != 100 {
		t.Fatal("parent PID not preserved")
	}

	if info.Name == nil || *info.Name != "synthetic" {
		t.Fatal("process name not preserved")
	}

	if info.StartedAt != nil || info.ElapsedMS != nil {
		t.Fatal("unqualified timing metadata returned")
	}

	if !info.ObservedAt.Equal(f.observed) ||
		info.ObservedAt.Location() != time.UTC {
		t.Fatal("incorrect partial observation timestamp")
	}
}

func assertLinuxFailure(
	t *testing.T,
	err error,
	message string,
	causes ...error,
) {
	t.Helper()

	if err == nil {
		t.Fatal("expected collection error")
	}

	if message != "" && !strings.Contains(err.Error(), message) {
		t.Fatalf("error got %q; missing %q", err, message)
	}

	for _, cause := range causes {
		if !errors.Is(err, cause) {
			t.Fatalf("error does not preserve cause %v: %v", cause, err)
		}
	}
}

func TestLinuxProcessAccessFailures(t *testing.T) {
	for _, tc := range []struct {
		name string
		pid  int
		err  error
	}{
		{"invalid_zero_pid", 0, nil},
		{"invalid_negative_pid", -1, nil},
		{"invalid_oversized_pid", 2147483648, nil},
		{"directory_access_denied", 4242, syscall.EACCES},
		{"directory_not_found", 4242, syscall.ENOENT},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLinuxCollectorFixture()
			f.pid = tc.pid
			f.openErr = tc.err

			info, err := collectLinuxProcessWithOps(f.pid, f.ops(t))

			if tc.err == nil {
				assertLinuxFailure(t, err, "invalid Linux process PID")
				f.assertCalls(t, []string{"clock"})
			} else {
				assertLinuxFailure(
					t, err, "open process directory", tc.err,
				)
				f.assertCalls(t, []string{
					"clock",
					"root.open:/proc/4242",
				})
			}

			assertLinuxUnknown(t, f, info)

			if f.closeCalls != 0 || f.statReads != 0 {
				t.Fatal("operations performed without acquired root")
			}
		})
	}
}

func TestLinuxProcessIdentityFailures(t *testing.T) {
	readFailure := errors.New("synthetic stat read failure")

	for _, tc := range []struct {
		name    string
		change  func(*linuxCollectorFixture)
		message string
		cause   error
		early   bool
	}{
		{
			"initial_read_failure",
			func(f *linuxCollectorFixture) {
				f.firstStatErr = readFailure
			},
			"read process stat", readFailure, true,
		},
		{
			"initial_malformed_record",
			func(f *linuxCollectorFixture) {
				f.initialStat = []byte("malformed")
			},
			"parse process stat", nil, true,
		},
		{
			"initial_pid_mismatch",
			func(f *linuxCollectorFixture) {
				f.initialStat = linuxFixtureStat(
					4343, "foreign", 200, 1000,
				)
			},
			"process PID mismatch", nil, true,
		},
		{
			"final_read_failure",
			func(f *linuxCollectorFixture) {
				f.finalStatErr = syscall.ESRCH
			},
			"read process stat", syscall.ESRCH, false,
		},
		{
			"final_malformed_record",
			func(f *linuxCollectorFixture) {
				f.finalStat = []byte("malformed")
			},
			"parse process stat", nil, false,
		},
		{
			"final_pid_mismatch",
			func(f *linuxCollectorFixture) {
				f.finalStat = linuxFixtureStat(
					4343, "foreign", 200, 1000,
				)
			},
			"process PID mismatch", nil, false,
		},
		{
			"changed_start_ticks",
			func(f *linuxCollectorFixture) {
				f.finalStat = linuxFixtureStat(
					f.pid, "replacement", 200, 1100,
				)
			},
			"process start ticks changed", nil, false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLinuxCollectorFixture()
			tc.change(f)

			info, err := collectLinuxProcessWithOps(f.pid, f.ops(t))

			assertLinuxFailure(t, err, tc.message)

			if tc.cause != nil {
				assertLinuxFailure(t, err, tc.message, tc.cause)
			}

			assertLinuxUnknown(t, f, info)

			want := linuxSuccessfulCollectionCalls()

			if tc.early {
				want = append(want[:3], "root.close")
			} else {
				want = append(want[:7], "root.close")
			}

			f.assertCalls(t, want)

			if f.closeCalls != 1 {
				t.Fatal("root must close exactly once")
			}
		})
	}
}

func TestLinuxProcessTimingFailures(t *testing.T) {
	readFailure := errors.New("synthetic timing read failure")

	for _, tc := range []struct {
		name    string
		path    string
		data    []byte
		readErr error
		message string
		reads   int
	}{
		{
			"auxv_read_failure",
			"/proc/self/auxv", nil, readFailure,
			"read auxiliary vector", 1,
		},
		{
			"auxv_parse_failure",
			"/proc/self/auxv", []byte{1}, nil,
			"parse clock frequency", 1,
		},
		{
			"boot_read_failure",
			"/proc/stat", nil, readFailure,
			"read system stat", 2,
		},
		{
			"boot_parse_failure",
			"/proc/stat", []byte("btime invalid\n"), nil,
			"parse boot timestamp", 2,
		},
		{
			"uptime_read_failure",
			"/proc/uptime", nil, readFailure,
			"read system uptime", 3,
		},
		{
			"uptime_parse_failure",
			"/proc/uptime", []byte("invalid 0\n"), nil,
			"parse system uptime", 3,
		},
		{
			"start_after_uptime",
			"/proc/uptime", []byte("5.00 10.00\n"), nil,
			"", 3,
		},
		{
			"creation_after_observation",
			"", nil, nil,
			"derived process creation timestamp exceeds observation time",
			3,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLinuxCollectorFixture()

			switch {
			case tc.readErr != nil:
				f.fileErrs[tc.path] = tc.readErr
			case tc.path != "":
				f.files[tc.path] = tc.data
			default:
				f.observed = time.Unix(f.boot+9, 0).UTC()
			}

			info, err := collectLinuxProcessWithOps(f.pid, f.ops(t))

			assertLinuxFailure(t, err, tc.message)

			if tc.readErr != nil {
				assertLinuxFailure(t, err, tc.message, tc.readErr)
			}

			assertLinuxPartial(t, f, info)

			want := linuxSuccessfulCollectionCalls()
			want = append(want[:3+tc.reads],
				"root.read:stat", "clock", "root.close",
			)

			f.assertCalls(t, want)

			if f.closeCalls != 1 {
				t.Fatal("root must close exactly once")
			}
		})
	}
}

func TestLinuxProcessCleanupFailures(t *testing.T) {
	closeFailure := errors.New("synthetic close failure")
	timingFailure := errors.New("synthetic timing failure")
	statFailure := errors.New("synthetic stat failure")

	t.Run("successful_collection_close_failure", func(t *testing.T) {
		f := newLinuxCollectorFixture()
		f.closeErr = closeFailure

		info, err := collectLinuxProcessWithOps(f.pid, f.ops(t))

		assertLinuxFailure(
			t, err, "close process directory", closeFailure,
		)

		if info.PID != f.pid ||
			info.Exists == nil ||
			!*info.Exists ||
			info.ParentPID == nil ||
			*info.ParentPID != 100 ||
			info.Name == nil ||
			*info.Name != "synthetic" ||
			info.StartedAt == nil ||
			!info.StartedAt.Equal(time.Unix(f.boot+10, 0)) ||
			info.ElapsedMS == nil ||
			*info.ElapsedMS != 10000 ||
			!info.ObservedAt.Equal(f.observed) {
			t.Fatal("valid observation lost after cleanup failure")
		}

		f.assertCalls(t, linuxSuccessfulCollectionCalls())
	})

	t.Run("initial_read_and_close_failure", func(t *testing.T) {
		f := newLinuxCollectorFixture()
		f.firstStatErr = statFailure
		f.closeErr = closeFailure

		info, err := collectLinuxProcessWithOps(f.pid, f.ops(t))

		assertLinuxFailure(
			t, err, "read process stat", statFailure, closeFailure,
		)
		assertLinuxFailure(t, err, "close process directory")
		assertLinuxUnknown(t, f, info)

		f.assertCalls(t, []string{
			"clock",
			"root.open:/proc/4242",
			"root.read:stat",
			"root.close",
		})
	})

	t.Run("timing_and_close_failure", func(t *testing.T) {
		f := newLinuxCollectorFixture()
		f.fileErrs["/proc/self/auxv"] = timingFailure
		f.closeErr = closeFailure

		info, err := collectLinuxProcessWithOps(f.pid, f.ops(t))

		assertLinuxFailure(
			t, err, "read auxiliary vector",
			timingFailure, closeFailure,
		)
		assertLinuxFailure(t, err, "close process directory")
		assertLinuxPartial(t, f, info)

		f.assertCalls(t, []string{
			"clock",
			"root.open:/proc/4242",
			"root.read:stat",
			"read:/proc/self/auxv",
			"root.read:stat",
			"clock",
			"root.close",
		})
	})

	t.Run("timing_final_read_and_close_failure", func(t *testing.T) {
		f := newLinuxCollectorFixture()
		f.fileErrs["/proc/self/auxv"] = timingFailure
		f.finalStatErr = statFailure
		f.closeErr = closeFailure

		info, err := collectLinuxProcessWithOps(f.pid, f.ops(t))

		assertLinuxFailure(
			t, err, "read auxiliary vector",
			timingFailure, statFailure, closeFailure,
		)
		assertLinuxFailure(t, err, "read process stat")
		assertLinuxFailure(t, err, "close process directory")
		assertLinuxUnknown(t, f, info)

		f.assertCalls(t, []string{
			"clock",
			"root.open:/proc/4242",
			"root.read:stat",
			"read:/proc/self/auxv",
			"root.read:stat",
			"root.close",
		})
	})
}
