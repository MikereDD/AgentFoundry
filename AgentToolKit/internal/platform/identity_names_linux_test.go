package platform

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestC03LinuxNativeNameBoundary(t *testing.T) {
	for _, name := range []string{"id-\xfe", "id-\xff", "id-\ufffd", "id-Ω日本"} {
		for _, cleanup := range []bool{false, true} {
			t.Run(fmt.Sprintf("%x/cleanup_%v", name, cleanup), func(t *testing.T) {
				f := newLinuxCollectorFixture()
				f.finalStat = linuxFixtureStat(f.pid, name, 100, 1000)
				closeErr := errors.New("synthetic close failure")
				if cleanup {
					f.closeErr = closeErr
				}
				info, err := collectLinuxProcessWithOps(f.pid, f.ops(t))
				invalid := name == "id-\xfe" || name == "id-\xff"
				if invalid {
					if info.Name != nil || err == nil || !strings.Contains(err.Error(), "process name cannot be represented as UTF-8") {
						t.Fatalf("unrepresentable name not isolated: info=%+v err=%v", info, err)
					}
				} else if info.Name == nil || *info.Name != name || (!cleanup && err != nil) {
					t.Fatalf("valid name changed: %+v %v", info, err)
				}
				if cleanup && !errors.Is(err, closeErr) {
					t.Fatal("cleanup failure lost")
				}
				if info.PID != f.pid || info.Exists == nil || !*info.Exists || info.ParentPID == nil || *info.ParentPID != 100 || info.StartedAt == nil || !info.StartedAt.Equal(time.Unix(f.boot+10, 0).UTC()) || info.ElapsedMS == nil || *info.ElapsedMS != 10000 || !info.ObservedAt.Equal(f.observed) {
					t.Fatal("independent observations lost")
				}
				f.assertCalls(t, linuxSuccessfulCollectionCalls())
			})
		}
	}
}

func TestC03LinuxNativeNameWithTimingErrors(t *testing.T) {
	t.Run("auxv_timing_error_and_cleanup", func(t *testing.T) {
		f := newLinuxCollectorFixture()
		f.finalStat = linuxFixtureStat(f.pid, "id-\xfe", 100, 1000)
		timingErr := errors.New("synthetic auxv read failure")
		closeErr := errors.New("synthetic close failure")
		f.fileErrs["/proc/self/auxv"] = timingErr
		f.closeErr = closeErr

		info, err := collectLinuxProcessWithOps(f.pid, f.ops(t))
		if info.Name != nil || info.StartedAt != nil || info.ElapsedMS != nil {
			t.Fatalf("expected nil name and timing on dual failure: %+v", info)
		}
		if !errors.Is(err, ErrProcessNameRepresentation) || !errors.Is(err, timingErr) || !errors.Is(err, closeErr) {
			t.Fatalf("expected joined name, timing, and cleanup errors; got: %v", err)
		}
		if info.PID != f.pid || info.Exists == nil || !*info.Exists || info.ParentPID == nil || *info.ParentPID != 100 || !info.ObservedAt.Equal(f.observed) {
			t.Fatalf("independent observations lost: %+v", info)
		}
	})

	t.Run("future_start_time_error", func(t *testing.T) {
		f := newLinuxCollectorFixture()
		f.finalStat = linuxFixtureStat(f.pid, "id-\xff", 100, 1000)
		f.observed = time.Unix(f.boot+5, 0).UTC()

		info, err := collectLinuxProcessWithOps(f.pid, f.ops(t))
		if info.Name != nil || info.StartedAt != nil || info.ElapsedMS != nil {
			t.Fatalf("expected nil name and timing on future-start failure: %+v", info)
		}
		if !errors.Is(err, ErrProcessNameRepresentation) || !strings.Contains(err.Error(), "derived process creation timestamp exceeds observation time") {
			t.Fatalf("expected joined name and future-start errors; got: %v", err)
		}
		if info.PID != f.pid || info.Exists == nil || !*info.Exists || info.ParentPID == nil || *info.ParentPID != 100 || !info.ObservedAt.Equal(f.observed) {
			t.Fatalf("independent observations lost: %+v", info)
		}
	})
}
