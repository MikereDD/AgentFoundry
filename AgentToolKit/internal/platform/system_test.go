package platform

import (
	"os"
	"runtime"
	"testing"
	"time"
)

func TestCollectSystem(t *testing.T) {
	before := time.Now().UTC()

	info, err := CollectSystem()

	after := time.Now().UTC()

	if err != nil {
		t.Fatalf("CollectSystem failed: %v", err)
	}

	t.Run("hostname", func(t *testing.T) {
		expected, err := os.Hostname()
		if err != nil {
			t.Fatal(err)
		}
		if info.Hostname == "" || info.Hostname != expected {
			t.Errorf("hostname = %q; want %q", info.Hostname, expected)
		}
	})

	t.Run("operating system", func(t *testing.T) {
		if info.OS != runtime.GOOS {
			t.Errorf("OS = %q; want %q", info.OS, runtime.GOOS)
		}
	})

	t.Run("architecture", func(t *testing.T) {
		if info.Architecture != runtime.GOARCH {
			t.Errorf("architecture = %q; want %q",
				info.Architecture, runtime.GOARCH)
		}
	})

	t.Run("logical CPUs", func(t *testing.T) {
		if info.LogicalCPUsAvailable < 1 ||
			info.LogicalCPUsAvailable != runtime.NumCPU() {
			t.Errorf("invalid CPU count: %d", info.LogicalCPUsAvailable)
		}
	})

	t.Run("Go version", func(t *testing.T) {
		if info.GoVersion != runtime.Version() {
			t.Errorf("Go version = %q; want %q",
				info.GoVersion, runtime.Version())
		}
	})

	t.Run("process ID", func(t *testing.T) {
		if info.PID != os.Getpid() {
			t.Errorf("PID = %d; want %d", info.PID, os.Getpid())
		}
	})

	t.Run("observation timestamp", func(t *testing.T) {
		if info.ObservedAt.Before(before) ||
			info.ObservedAt.After(after) {
			t.Errorf("timestamp outside observation window: %v",
				info.ObservedAt)
		}
		if info.ObservedAt.Location() != time.UTC {
			t.Error("observation timestamp must be UTC")
		}
	})
}
