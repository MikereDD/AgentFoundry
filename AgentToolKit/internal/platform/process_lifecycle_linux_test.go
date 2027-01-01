package platform

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const linuxLifecycleChildEnv = "ATK_LINUX_LIFECYCLE_CHILD"

func TestLinuxLifecycleChild(t *testing.T) {
	if os.Getenv(linuxLifecycleChildEnv) != "1" {
		return
	}

	// Remain alive while the parent owns the input pipe.
	// EOF also permits termination if the parent disappears.
	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		t.Fatal(err)
	}
}

func TestLinuxProcessLifecycle(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 15*time.Second,
	)
	defer cancel()

	cmd := exec.CommandContext(
		ctx,
		executable,
		"-test.run=^TestLinuxLifecycleChild$",
		"-test.count=1",
	)

	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, linuxLifecycleChildEnv+"=") {
			cmd.Env = append(cmd.Env, entry)
		}
	}

	cmd.Env = append(cmd.Env, linuxLifecycleChildEnv+"=1")

	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}

	before := time.Now().UTC()

	if err := cmd.Start(); err != nil {
		_ = input.Close()
		t.Fatal(err)
	}

	pid := cmd.Process.Pid
	reaped := false

	defer func() {
		_ = input.Close()

		if !reaped {
			if err := cmd.Process.Kill(); err != nil &&
				!errors.Is(err, os.ErrProcessDone) {
				t.Errorf("child cleanup kill: %v", err)
			}

			_ = cmd.Wait()
		}
	}()

	collector := LinuxProcessCollector{}

	var first ProcessInfo

	collect := func(t *testing.T) ProcessInfo {
		t.Helper()

		info, err := collector.CollectProcess(pid)
		if err != nil {
			t.Fatal(err)
		}

		if info.PID != pid ||
			info.Exists == nil ||
			!*info.Exists {
			t.Fatal("child identity not confirmed")
		}

		if info.ParentPID == nil ||
			*info.ParentPID != os.Getpid() {
			t.Fatal("incorrect child parent PID")
		}

		if info.Name == nil || *info.Name == "" {
			t.Fatal("child process name unavailable")
		}

		if info.StartedAt == nil ||
			info.StartedAt.IsZero() ||
			info.StartedAt.Location() != time.UTC {
			t.Fatal("invalid child creation timestamp")
		}

		if info.ElapsedMS == nil || *info.ElapsedMS < 0 {
			t.Fatal("invalid child elapsed time")
		}

		if info.StartedAt.After(info.ObservedAt) {
			t.Fatal("creation timestamp exceeds observation")
		}

		return info
	}

	if !t.Run("new_child_observation", func(t *testing.T) {
		first = collect(t)

		// Linux btime has whole-second precision.
		// Allow bounded rounding uncertainty.
		if first.StartedAt.Before(before.Add(-2 * time.Second)) {
			t.Fatal("creation timestamp predates child launch")
		}

		t.Logf(
			"child PID=%d PPID=%d started=%s elapsed=%dms",
			first.PID,
			*first.ParentPID,
			first.StartedAt.Format(time.RFC3339Nano),
			*first.ElapsedMS,
		)
	}) {
		t.FailNow()
	}

	if !t.Run("stable_identity_and_elapsed", func(t *testing.T) {
		time.Sleep(250 * time.Millisecond)

		second := collect(t)

		if !second.StartedAt.Equal(*first.StartedAt) {
			t.Fatal("child creation identity changed")
		}

		if *second.ElapsedMS <= *first.ElapsedMS {
			t.Fatal("child elapsed time did not advance")
		}

		if second.ObservedAt.Before(first.ObservedAt) {
			t.Fatal("observation timestamp moved backwards")
		}

		t.Logf(
			"elapsed progression: %dms -> %dms",
			*first.ElapsedMS,
			*second.ElapsedMS,
		)
	}) {
		t.FailNow()
	}

	if !t.Run("owned_child_termination", func(t *testing.T) {
		if err := cmd.Process.Kill(); err != nil {
			t.Fatal(err)
		}

		err := cmd.Wait()
		reaped = true

		var exitErr *exec.ExitError

		if !errors.As(err, &exitErr) {
			t.Fatalf("expected terminated child: %v", err)
		}

		if cmd.ProcessState == nil ||
			cmd.ProcessState.Success() {
			t.Fatal("child termination not established")
		}

		t.Logf("owned child PID=%d reaped", pid)
	}) {
		t.FailNow()
	}

	t.Run("post_termination_uncertainty", func(t *testing.T) {
		info, err := collector.CollectProcess(pid)

		if err == nil {
			t.Fatal("expected unavailable process observation")
		}

		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unexpected post-termination error: %v", err)
		}

		if info.PID != pid {
			t.Fatal("requested PID not preserved")
		}

		if info.Exists != nil ||
			info.ParentPID != nil ||
			info.Name != nil ||
			info.StartedAt != nil ||
			info.ElapsedMS != nil {
			t.Fatal("unqualified process metadata returned")
		}

		if info.ObservedAt.IsZero() ||
			info.ObservedAt.Location() != time.UTC {
			t.Fatal("invalid observation timestamp")
		}

		t.Logf("post-termination observation: %v", err)
	})
}
