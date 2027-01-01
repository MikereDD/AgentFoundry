package platform

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestLinuxProcessCollectorNative(t *testing.T) {
	collector := LinuxProcessCollector{}
	pid := os.Getpid()

	collect := func(t *testing.T) ProcessInfo {
		t.Helper()

		info, err := collector.CollectProcess(pid)
		if err != nil {
			t.Fatalf("collect self: %v", err)
		}

		if info.PID != pid {
			t.Fatalf("PID got %d; want %d", info.PID, pid)
		}

		if info.Exists == nil || !*info.Exists {
			t.Fatal("self existence not confirmed")
		}

		return info
	}

	t.Run("complete_self_observation", func(t *testing.T) {
		info := collect(t)

		if info.ParentPID == nil ||
			info.Name == nil ||
			info.StartedAt == nil ||
			info.ElapsedMS == nil {
			t.Fatalf("incomplete self observation: %+v", info)
		}

		t.Logf(
			"PID=%d PPID=%d name=%q started=%s elapsed_ms=%d",
			info.PID,
			*info.ParentPID,
			*info.Name,
			info.StartedAt.Format(time.RFC3339Nano),
			*info.ElapsedMS,
		)
	})

	t.Run("metadata_consistency", func(t *testing.T) {
		info := collect(t)

		if info.ParentPID == nil ||
			*info.ParentPID != os.Getppid() {
			t.Fatal("parent PID mismatch")
		}

		comm, err := os.ReadFile("/proc/self/comm")
		if err != nil {
			t.Fatal(err)
		}

		want := strings.TrimSuffix(string(comm), "\n")

		if info.Name == nil || *info.Name != want {
			t.Fatalf("process name mismatch; want %q", want)
		}
	})

	t.Run("timing_consistency", func(t *testing.T) {
		info := collect(t)

		if info.StartedAt == nil ||
			info.StartedAt.IsZero() {
			t.Fatal("missing creation timestamp")
		}

		if info.StartedAt.Location() != time.UTC {
			t.Fatal("creation timestamp must use UTC")
		}

		if info.StartedAt.After(info.ObservedAt) {
			t.Fatal("creation timestamp exceeds observation")
		}

		if info.ElapsedMS == nil || *info.ElapsedMS < 0 {
			t.Fatal("invalid elapsed time")
		}
	})

	t.Run("stable_identity", func(t *testing.T) {
		first := collect(t)
		second := collect(t)

		if first.StartedAt == nil ||
			second.StartedAt == nil {
			t.Fatal("missing creation timestamp")
		}

		if !first.StartedAt.Equal(*second.StartedAt) {
			t.Fatal("creation timestamp changed")
		}
	})

	t.Run("elapsed_progression", func(t *testing.T) {
		first := collect(t)

		time.Sleep(250 * time.Millisecond)

		second := collect(t)

		if first.ElapsedMS == nil ||
			second.ElapsedMS == nil {
			t.Fatal("missing elapsed time")
		}

		if *second.ElapsedMS <= *first.ElapsedMS {
			t.Fatal("elapsed time did not increase")
		}

		t.Logf(
			"elapsed progression: %d -> %d ms",
			*first.ElapsedMS,
			*second.ElapsedMS,
		)
	})

	t.Run("observation_timestamp", func(t *testing.T) {
		before := time.Now().UTC()
		info := collect(t)
		after := time.Now().UTC()

		if info.ObservedAt.Location() != time.UTC {
			t.Fatal("observation timestamp must use UTC")
		}

		if info.ObservedAt.Before(before) ||
			info.ObservedAt.After(after) {
			t.Fatal("observation outside collection interval")
		}
	})

	invalid := []struct {
		name string
		pid  int
	}{
		{"invalid_zero_pid", 0},
		{"invalid_negative_pid", -1},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			info, err := collector.CollectProcess(tc.pid)

			if err == nil {
				t.Fatal("expected invalid PID error")
			}

			if info.PID != tc.pid {
				t.Fatal("requested PID not preserved")
			}

			if info.Exists != nil ||
				info.ParentPID != nil ||
				info.Name != nil ||
				info.StartedAt != nil ||
				info.ElapsedMS != nil {
				t.Fatal("unexpected process metadata")
			}
		})
	}
}
