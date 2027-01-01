package platform

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

type linuxFixtureRoot struct {
	read  func(string) ([]byte, error)
	close func() error
}

func (r *linuxFixtureRoot) ReadFile(name string) ([]byte, error) {
	return r.read(name)
}

func (r *linuxFixtureRoot) Close() error {
	return r.close()
}

type linuxCollectorFixture struct {
	pid      int
	boot     int64
	initial  time.Time
	observed time.Time

	calls      []string
	statReads  int
	closeCalls int
	clockCalls int

	initialStat []byte
	finalStat   []byte

	openErr      error
	firstStatErr error
	finalStatErr error
	closeErr     error

	files    map[string][]byte
	fileErrs map[string]error
}

func linuxFixtureStat(
	pid int,
	name string,
	parent int,
	start uint64,
) []byte {
	fields := []string{"S", fmt.Sprint(parent)}

	for len(fields) < 19 {
		fields = append(fields, "0")
	}

	fields = append(fields, fmt.Sprint(start))

	return []byte(fmt.Sprintf(
		"%d (%s) %s\n",
		pid,
		name,
		strings.Join(fields, " "),
	))
}

func newLinuxCollectorFixture() *linuxCollectorFixture {
	const boot int64 = 1796686537

	auxv := make([]byte, 32)
	binary.LittleEndian.PutUint64(auxv[0:8], 17)
	binary.LittleEndian.PutUint64(auxv[8:16], 100)

	return &linuxCollectorFixture{
		pid:      4242,
		boot:     boot,
		initial:  time.Unix(boot+20, 0).UTC(),
		observed: time.Unix(boot+20, 100000000).UTC(),

		initialStat: linuxFixtureStat(
			4242, "synthetic", 100, 1000,
		),
		finalStat: linuxFixtureStat(
			4242, "synthetic", 100, 1000,
		),

		files: map[string][]byte{
			"/proc/self/auxv": auxv,
			"/proc/stat": []byte(
				fmt.Sprintf("btime %d\n", boot),
			),
			"/proc/uptime": []byte("20.00 40.00\n"),
		},
		fileErrs: make(map[string]error),
	}
}

func (f *linuxCollectorFixture) ops(t *testing.T) linuxProcessOps {
	t.Helper()

	root := &linuxFixtureRoot{
		read: func(name string) ([]byte, error) {
			f.calls = append(f.calls, "root.read:"+name)
			f.statReads++

			if name != "stat" {
				t.Fatalf("unexpected root-relative read: %s", name)
			}

			switch f.statReads {
			case 1:
				return f.initialStat, f.firstStatErr
			case 2:
				return f.finalStat, f.finalStatErr
			default:
				t.Fatal("unexpected additional stat read")
				return nil, nil
			}
		},
		close: func() error {
			f.calls = append(f.calls, "root.close")
			f.closeCalls++
			return f.closeErr
		},
	}

	return linuxProcessOps{
		openRoot: func(path string) (linuxProcessRoot, error) {
			f.calls = append(f.calls, "root.open:"+path)

			want := fmt.Sprintf("/proc/%d", f.pid)

			if path != want {
				t.Fatalf("root path got %q; want %q", path, want)
			}

			if f.openErr != nil {
				return nil, f.openErr
			}

			return root, nil
		},

		readFile: func(path string) ([]byte, error) {
			f.calls = append(f.calls, "read:"+path)

			if err := f.fileErrs[path]; err != nil {
				return nil, err
			}

			data, ok := f.files[path]
			if !ok {
				t.Fatalf("unexpected system read: %s", path)
			}

			return data, nil
		},

		now: func() time.Time {
			f.calls = append(f.calls, "clock")
			f.clockCalls++

			switch f.clockCalls {
			case 1:
				return f.initial
			case 2:
				return f.observed
			default:
				t.Fatal("unexpected clock observation")
				return time.Time{}
			}
		},

		wordSize:  8,
		byteOrder: binary.LittleEndian,
	}
}

func (f *linuxCollectorFixture) assertCalls(
	t *testing.T,
	want []string,
) {
	t.Helper()

	if !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("operation order got %v; want %v", f.calls, want)
	}
}

func linuxSuccessfulCollectionCalls() []string {
	return []string{
		"clock",
		"root.open:/proc/4242",
		"root.read:stat",
		"read:/proc/self/auxv",
		"read:/proc/stat",
		"read:/proc/uptime",
		"root.read:stat",
		"clock",
		"root.close",
	}
}

func TestLinuxProcessSuccess(t *testing.T) {
	t.Run("complete_observation", func(t *testing.T) {
		f := newLinuxCollectorFixture()

		info, err := collectLinuxProcessWithOps(f.pid, f.ops(t))
		if err != nil {
			t.Fatal(err)
		}

		if info.PID != f.pid ||
			info.Exists == nil ||
			!*info.Exists {
			t.Fatal("incorrect process identity")
		}

		if info.ParentPID == nil || *info.ParentPID != 100 {
			t.Fatal("incorrect parent PID")
		}

		if info.Name == nil || *info.Name != "synthetic" {
			t.Fatal("incorrect process name")
		}

		wantStart := time.Unix(f.boot+10, 0).UTC()

		if info.StartedAt == nil ||
			!info.StartedAt.Equal(wantStart) ||
			info.StartedAt.Location() != time.UTC {
			t.Fatal("incorrect creation timestamp")
		}

		if info.ElapsedMS == nil || *info.ElapsedMS != 10000 {
			t.Fatal("incorrect elapsed time")
		}

		if !info.ObservedAt.Equal(f.observed) ||
			info.ObservedAt.Location() != time.UTC {
			t.Fatal("incorrect observation timestamp")
		}

		f.assertCalls(t, linuxSuccessfulCollectionCalls())
	})

	t.Run("retained_root_identity", func(t *testing.T) {
		f := newLinuxCollectorFixture()

		_, err := collectLinuxProcessWithOps(f.pid, f.ops(t))
		if err != nil {
			t.Fatal(err)
		}

		if f.statReads != 2 {
			t.Fatalf("stat reads got %d; want 2", f.statReads)
		}

		f.assertCalls(t, linuxSuccessfulCollectionCalls())
	})

	t.Run("final_metadata_used", func(t *testing.T) {
		f := newLinuxCollectorFixture()

		f.finalStat = linuxFixtureStat(
			f.pid, "renamed", 200, 1000,
		)

		info, err := collectLinuxProcessWithOps(f.pid, f.ops(t))
		if err != nil {
			t.Fatal(err)
		}

		if info.Name == nil || *info.Name != "renamed" {
			t.Fatal("final process name not used")
		}

		if info.ParentPID == nil || *info.ParentPID != 200 {
			t.Fatal("final parent PID not used")
		}

		f.assertCalls(t, linuxSuccessfulCollectionCalls())
	})

	t.Run("empty_name_unavailable", func(t *testing.T) {
		f := newLinuxCollectorFixture()

		f.finalStat = linuxFixtureStat(f.pid, "", 100, 1000)

		info, err := collectLinuxProcessWithOps(f.pid, f.ops(t))
		if err != nil {
			t.Fatal(err)
		}

		if info.Name != nil {
			t.Fatal("empty name must be unavailable")
		}

		if info.Exists == nil || !*info.Exists {
			t.Fatal("process existence not confirmed")
		}

		f.assertCalls(t, linuxSuccessfulCollectionCalls())
	})

	t.Run("successful_resource_cleanup", func(t *testing.T) {
		f := newLinuxCollectorFixture()

		_, err := collectLinuxProcessWithOps(f.pid, f.ops(t))
		if err != nil {
			t.Fatal(err)
		}

		if f.closeCalls != 1 {
			t.Fatalf("close calls got %d; want 1", f.closeCalls)
		}

		if f.clockCalls != 2 {
			t.Fatalf("clock calls got %d; want 2", f.clockCalls)
		}

		f.assertCalls(t, linuxSuccessfulCollectionCalls())
	})
}
