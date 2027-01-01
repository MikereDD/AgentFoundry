package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWindowsProcessCollector(t *testing.T) {
	collector := WindowsProcessCollector{}

	t.Run("complete_self_observation", func(t *testing.T) {
		info, err := collector.CollectProcess(os.Getpid())

		if err != nil {
			t.Fatal(err)
		}

		if info.Exists == nil || !*info.Exists {
			t.Fatal("current process must exist")
		}

		if info.PID != os.Getpid() {
			t.Error("unexpected PID")
		}

		if info.ParentPID == nil {
			t.Error("parent PID unavailable")
		}

		if info.Name == nil || *info.Name == "" {
			t.Error("process name unavailable")
		}

		if info.StartedAt == nil {
			t.Error("creation timestamp unavailable")
		}

		if info.ElapsedMS == nil {
			t.Error("elapsed time unavailable")
		}
	})

	t.Run("metadata_consistency", func(t *testing.T) {
		info, err := collector.CollectProcess(os.Getpid())

		if err != nil {
			t.Fatal(err)
		}

		executable, err := os.Executable()

		if err != nil {
			t.Fatal(err)
		}

		if info.Name == nil ||
			!strings.EqualFold(
				*info.Name, filepath.Base(executable),
			) {
			t.Error("unexpected executable name")
		}

		parent := os.Getppid()

		if parent < 0 {
			t.Fatal("expected parent PID unavailable")
		}

		if info.ParentPID == nil ||
			*info.ParentPID != parent {
			t.Error("unexpected parent PID")
		}
	})

	t.Run("timing_consistency", func(t *testing.T) {
		info, err := collector.CollectProcess(os.Getpid())

		if err != nil {
			t.Fatal(err)
		}

		if info.StartedAt == nil || info.ElapsedMS == nil {
			t.Fatal("timing information unavailable")
		}

		if info.StartedAt.IsZero() {
			t.Error("creation timestamp must not be zero")
		}

		if info.StartedAt.Location() != time.UTC {
			t.Error("creation timestamp must be UTC")
		}

		if info.StartedAt.After(info.ObservedAt) {
			t.Error("creation timestamp exceeds observation")
		}

		expected := info.ObservedAt.Sub(
			*info.StartedAt,
		).Milliseconds()

		if *info.ElapsedMS != expected || expected < 0 {
			t.Error("inconsistent elapsed time")
		}
	})

	t.Run("stable_identity", func(t *testing.T) {
		first, err := collector.CollectProcess(os.Getpid())

		if err != nil {
			t.Fatal(err)
		}

		second, err := collector.CollectProcess(os.Getpid())

		if err != nil {
			t.Fatal(err)
		}

		if first.StartedAt == nil || second.StartedAt == nil {
			t.Fatal("creation identity unavailable")
		}

		if first.PID != second.PID ||
			!first.StartedAt.Equal(*second.StartedAt) {
			t.Error("process identity changed")
		}
	})

	t.Run("observation_timestamp", func(t *testing.T) {
		before := time.Now().UTC()

		info, err := collector.CollectProcess(os.Getpid())

		after := time.Now().UTC()

		if err != nil {
			t.Fatal(err)
		}

		if info.ObservedAt.Before(before) ||
			info.ObservedAt.After(after) {
			t.Error("observation outside collection interval")
		}

		if info.ObservedAt.Location() != time.UTC {
			t.Error("observation timestamp must be UTC")
		}
	})

	t.Run("invalid_zero_pid", func(t *testing.T) {
		info, err := collector.CollectProcess(0)

		if err == nil || info.Exists != nil {
			t.Error("invalid PID must remain unknown")
		}
	})

	t.Run("invalid_negative_pid", func(t *testing.T) {
		info, err := collector.CollectProcess(-1)

		if err == nil || info.Exists != nil {
			t.Error("invalid PID must remain unknown")
		}
	})
}
