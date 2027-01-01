package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWindowsSnapshot(t *testing.T) {
	t.Run("self_exists", func(t *testing.T) {
		info, err := collectWindowsSnapshot(os.Getpid())

		if err != nil {
			t.Fatal(err)
		}

		if info.Exists == nil || !*info.Exists {
			t.Fatal("current process must exist")
		}

		if info.PID != os.Getpid() {
			t.Error("unexpected process ID")
		}
	})

	t.Run("self_parent", func(t *testing.T) {
		info, err := collectWindowsSnapshot(os.Getpid())

		if err != nil {
			t.Fatal(err)
		}

		expected := os.Getppid()

		if expected < 0 {
			t.Fatal("unable to establish expected parent PID")
		}

		if info.ParentPID == nil ||
			*info.ParentPID != expected {
			t.Errorf("expected parent PID %d", expected)
		}
	})

	t.Run("self_executable_name", func(t *testing.T) {
		executable, err := os.Executable()

		if err != nil {
			t.Fatal(err)
		}

		info, err := collectWindowsSnapshot(os.Getpid())

		if err != nil {
			t.Fatal(err)
		}

		expected := filepath.Base(executable)

		if info.Name == nil ||
			!strings.EqualFold(*info.Name, expected) {
			t.Errorf("expected executable name %q", expected)
		}
	})

	t.Run("observation_timestamp", func(t *testing.T) {
		before := time.Now().UTC()

		info, err := collectWindowsSnapshot(os.Getpid())

		after := time.Now().UTC()

		if err != nil {
			t.Fatal(err)
		}

		if info.ObservedAt.Before(before) ||
			info.ObservedAt.After(after) {
			t.Error("observation timestamp outside collection interval")
		}

		if info.ObservedAt.Location() != time.UTC {
			t.Error("observation timestamp must be UTC")
		}
	})

	t.Run("uncollected_fields_remain_unknown", func(t *testing.T) {
		info, err := collectWindowsSnapshot(os.Getpid())

		if err != nil {
			t.Fatal(err)
		}

		if info.StartedAt != nil {
			t.Error("snapshot must not invent process start time")
		}

		if info.ElapsedMS != nil {
			t.Error("snapshot must not invent elapsed time")
		}
	})

	t.Run("invalid_zero_pid", func(t *testing.T) {
		info, err := collectWindowsSnapshot(0)

		if err == nil {
			t.Fatal("expected invalid PID error")
		}

		if info.Exists != nil {
			t.Error("invalid PID must not establish existence")
		}
	})

	t.Run("invalid_negative_pid", func(t *testing.T) {
		info, err := collectWindowsSnapshot(-1)

		if err == nil {
			t.Fatal("expected invalid PID error")
		}

		if info.Exists != nil {
			t.Error("invalid PID must not establish existence")
		}
	})
}
