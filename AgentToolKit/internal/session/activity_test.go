package session

import (
	"errors"
	"fmt"
	"io/fs"
	"testing"
	"time"
)

type activityFileInfo struct {
	size     int64
	mode     fs.FileMode
	modified time.Time
}

func (f activityFileInfo) Name() string {
	return "reviewer.log"
}

func (f activityFileInfo) Size() int64 {
	return f.size
}

func (f activityFileInfo) Mode() fs.FileMode {
	return f.mode
}

func (f activityFileInfo) ModTime() time.Time {
	return f.modified
}

func (f activityFileInfo) IsDir() bool {
	return f.mode.IsDir()
}

func (f activityFileInfo) Sys() any {
	return nil
}

func TestCollectActivityMetadata(t *testing.T) {
	stamp := time.Date(
		2026, 12, 29, 12, 0, 0, 0,
		time.FixedZone("CST", -6*60*60),
	)

	modified := stamp.Add(-time.Minute)

	for _, size := range []int64{0, 4096} {
		t.Run(fmt.Sprintf("size_%d", size), func(t *testing.T) {
			calls := 0

			got, err := collectActivityWithOps(
				"reviewer.log",
				activityOps{
					stat: func(path string) (fs.FileInfo, error) {
						calls++

						if path != "reviewer.log" {
							t.Fatalf("unexpected path: %q", path)
						}

						return activityFileInfo{
							size:     size,
							mode:     0600,
							modified: modified,
						}, nil
					},
					now: func() time.Time {
						if calls != 1 {
							t.Fatal("clock called before metadata query")
						}

						return stamp
					},
				},
			)

			if err != nil {
				t.Fatal(err)
			}

			if calls != 1 {
				t.Fatalf("unexpected query count: %d", calls)
			}

			if got.Path != "reviewer.log" {
				t.Fatal("requested path not preserved")
			}

			if got.Provenance != ProvenanceObserved {
				t.Fatal("expected observed provenance")
			}

			if got.Exists == nil || !*got.Exists {
				t.Fatal("expected observed presence")
			}

			if got.SizeBytes == nil || *got.SizeBytes != size {
				t.Fatal("incorrect file size")
			}

			if got.ModifiedAt == nil ||
				!got.ModifiedAt.Equal(modified) ||
				got.ModifiedAt.Location() != time.UTC {
				t.Fatal("incorrect modification timestamp")
			}

			if got.ObservedAt == nil ||
				!got.ObservedAt.Equal(stamp) ||
				got.ObservedAt.Location() != time.UTC {
				t.Fatal("incorrect observation timestamp")
			}
		})
	}
}

func TestCollectActivityFailures(t *testing.T) {
	stamp := time.Date(
		2026, 12, 29, 18, 0, 0, 0, time.UTC,
	)

	unexpected := errors.New("metadata query failed")

	tests := []struct {
		name     string
		queryErr error
		absent   bool
	}{
		{"not_found", fs.ErrNotExist, true},
		{
			"wrapped_not_found",
			&fs.PathError{
				Op:   "stat",
				Path: "reviewer.log",
				Err:  fs.ErrNotExist,
			},
			true,
		},
		{"permission_denied", fs.ErrPermission, false},
		{
			"wrapped_permission_denied",
			&fs.PathError{
				Op:   "stat",
				Path: "reviewer.log",
				Err:  fs.ErrPermission,
			},
			false,
		},
		{"unexpected_error", unexpected, false},
		{"nil_metadata", nil, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := collectActivityWithOps(
				"reviewer.log",
				activityOps{
					stat: func(string) (fs.FileInfo, error) {
						return nil, tc.queryErr
					},
					now: func() time.Time {
						return stamp
					},
				},
			)

			if got.Path != "reviewer.log" {
				t.Fatal("requested path not preserved")
			}

			if got.ObservedAt == nil ||
				!got.ObservedAt.Equal(stamp) {
				t.Fatal("query timestamp unavailable")
			}

			if got.SizeBytes != nil || got.ModifiedAt != nil {
				t.Fatal("metadata must remain unavailable")
			}

			if tc.absent {
				if err != nil {
					t.Fatal(err)
				}

				if got.Exists == nil || *got.Exists {
					t.Fatal("expected observed absence")
				}

				if got.Provenance != ProvenanceObserved {
					t.Fatal("incorrect absence provenance")
				}

				return
			}

			if err == nil {
				t.Fatal("expected collection error")
			}

			if tc.queryErr != nil &&
				!errors.Is(err, tc.queryErr) {
				t.Fatal("original error not preserved")
			}

			if got.Exists != nil {
				t.Fatal("failure must not establish existence")
			}

			if got.Provenance != ProvenanceUnavailable {
				t.Fatal("incorrect failure provenance")
			}
		})
	}
}

func TestCollectActivityUnsupportedMetadata(t *testing.T) {
	tests := []struct {
		name string
		mode fs.FileMode
		size int64
	}{
		{"directory", fs.ModeDir, 4096},
		{"named_pipe", fs.ModeNamedPipe, 0},
		{"device", fs.ModeDevice, 0},
		{"socket", fs.ModeSocket, 0},
		{"symlink_metadata", fs.ModeSymlink, 0},
		{"negative_size", 0600, -1},
	}

	stamp := time.Date(
		2026, 12, 29, 18, 0, 0, 0, time.UTC,
	)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := collectActivityWithOps(
				"reviewer.log",
				activityOps{
					stat: func(string) (fs.FileInfo, error) {
						return activityFileInfo{
							mode:     tc.mode,
							size:     tc.size,
							modified: stamp,
						}, nil
					},
					now: func() time.Time {
						return stamp
					},
				},
			)

			if err == nil {
				t.Fatal("expected unsupported metadata error")
			}

			if got.Exists == nil || !*got.Exists {
				t.Fatal("observed presence must be retained")
			}

			if got.Provenance != ProvenanceObserved {
				t.Fatal("incorrect presence provenance")
			}

			if got.SizeBytes != nil || got.ModifiedAt != nil {
				t.Fatal("unsupported metadata must remain unavailable")
			}

			if got.ObservedAt == nil ||
				!got.ObservedAt.Equal(stamp) {
				t.Fatal("observation timestamp unavailable")
			}
		})
	}
}

func TestCollectActivityInvalidPaths(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{"empty", ""},
		{"spaces", "   "},
		{"whitespace", "\t\r\n"},
		{"embedded_nul", "reviewer\x00.log"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := collectActivityWithOps(
				tc.path,
				activityOps{
					stat: func(string) (fs.FileInfo, error) {
						t.Fatal("invalid input reached filesystem")
						return nil, nil
					},
					now: func() time.Time {
						t.Fatal("invalid input reached clock")
						return time.Time{}
					},
				},
			)

			if err == nil {
				t.Fatal("expected input validation error")
			}

			if got.Path != tc.path {
				t.Fatal("requested path not preserved")
			}

			if got.Provenance != ProvenanceUnavailable {
				t.Fatal("incorrect provenance")
			}

			if got.ObservedAt != nil ||
				got.Exists != nil ||
				got.SizeBytes != nil ||
				got.ModifiedAt != nil {
				t.Fatal("invalid input produced observations")
			}
		})
	}
}

func TestCollectActivityPathPreservation(t *testing.T) {
	path := " reviewer.log "

	got, err := collectActivityWithOps(
		path,
		activityOps{
			stat: func(actual string) (fs.FileInfo, error) {
				if actual != path {
					t.Fatal("path was silently modified")
				}

				return nil, fs.ErrNotExist
			},
			now: time.Now,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if got.Path != path {
		t.Fatal("original path not preserved")
	}
}
