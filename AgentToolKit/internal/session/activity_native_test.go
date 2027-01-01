package session

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func requireNativeActivity(
	t *testing.T,
	path string,
	expectedSize int64,
) ActivityObservation {
	t.Helper()

	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	lower := time.Now()

	got, err := (FileActivityCollector{}).CollectActivity(path)

	upper := time.Now()

	if err != nil {
		t.Fatal(err)
	}

	if got.Path != path {
		t.Fatal("requested path not preserved")
	}

	if got.Provenance != ProvenanceObserved {
		t.Fatal("expected observed provenance")
	}

	if got.Exists == nil || !*got.Exists {
		t.Fatal("expected observed presence")
	}

	if got.SizeBytes == nil || *got.SizeBytes != expectedSize {
		t.Fatal("incorrect observed size")
	}

	if got.ModifiedAt == nil ||
		!got.ModifiedAt.Equal(before.ModTime()) ||
		got.ModifiedAt.Location() != time.UTC {
		t.Fatal("incorrect modification timestamp")
	}

	if got.ObservedAt == nil ||
		got.ObservedAt.Location() != time.UTC {
		t.Fatal("invalid observation timestamp")
	}

	if upper.Before(lower) {
		t.Fatal("wall clock moved backward during test")
	}

	if got.ObservedAt.Before(lower) ||
		got.ObservedAt.After(upper) {
		t.Fatal("observation timestamp outside query interval")
	}

	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if after.Size() != before.Size() ||
		!after.ModTime().Equal(before.ModTime()) ||
		after.Mode() != before.Mode() {
		t.Fatal("source metadata changed during observation")
	}

	return got
}

func TestNativeActivityCollector(t *testing.T) {
	t.Run("regular_file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "reviewer.log")
		content := []byte("reviewer activity\n")

		if err := os.WriteFile(path, content, 0600); err != nil {
			t.Fatal(err)
		}

		requireNativeActivity(t, path, int64(len(content)))

		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(after, content) {
			t.Fatal("source content changed")
		}
	})

	t.Run("empty_file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "empty.log")

		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}

		requireNativeActivity(t, path, 0)
	})

	t.Run("missing_file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing.log")

		got, err := (FileActivityCollector{}).CollectActivity(path)

		if err != nil {
			t.Fatal(err)
		}

		if got.Exists == nil || *got.Exists {
			t.Fatal("expected observed absence")
		}

		if got.Provenance != ProvenanceObserved ||
			got.ObservedAt == nil {
			t.Fatal("absence provenance unavailable")
		}

		if got.SizeBytes != nil || got.ModifiedAt != nil {
			t.Fatal("absent file produced metadata")
		}

		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("missing source was unexpectedly created")
		}
	})

	t.Run("directory", func(t *testing.T) {
		path := t.TempDir()

		got, err := (FileActivityCollector{}).CollectActivity(path)

		if err == nil {
			t.Fatal("directory must be rejected")
		}

		if got.Exists == nil || !*got.Exists {
			t.Fatal("observed directory presence lost")
		}

		if got.Provenance != ProvenanceObserved ||
			got.ObservedAt == nil {
			t.Fatal("directory provenance unavailable")
		}

		if got.SizeBytes != nil || got.ModifiedAt != nil {
			t.Fatal("unsupported source produced metadata")
		}
	})

	t.Run("unicode_and_spaces", func(t *testing.T) {
		path := filepath.Join(
			t.TempDir(), "reviewer \u03bb activity.log",
		)

		if err := os.WriteFile(path, []byte("abc"), 0600); err != nil {
			t.Fatal(err)
		}

		requireNativeActivity(t, path, 3)
	})

	t.Run("append_between_observations", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "growth.log")

		if err := os.WriteFile(path, []byte("abc"), 0600); err != nil {
			t.Fatal(err)
		}

		first := requireNativeActivity(t, path, 3)

		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}

		_, writeErr := f.WriteString("defgh")
		closeErr := f.Close()

		if writeErr != nil {
			t.Fatal(writeErr)
		}

		if closeErr != nil {
			t.Fatal(closeErr)
		}

		second := requireNativeActivity(t, path, 8)

		if *second.SizeBytes-*first.SizeBytes != 5 {
			t.Fatal("incorrect observed size change")
		}
	})

	t.Run("truncate_between_observations", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "truncate.log")

		if err := os.WriteFile(path, []byte("abcdef"), 0600); err != nil {
			t.Fatal(err)
		}

		requireNativeActivity(t, path, 6)

		if err := os.Truncate(path, 2); err != nil {
			t.Fatal(err)
		}

		requireNativeActivity(t, path, 2)
	})

	t.Run("remove_between_observations", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "removed.log")

		if err := os.WriteFile(path, []byte("abc"), 0600); err != nil {
			t.Fatal(err)
		}

		requireNativeActivity(t, path, 3)

		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}

		got, err := (FileActivityCollector{}).CollectActivity(path)

		if err != nil {
			t.Fatal(err)
		}

		if got.Exists == nil || *got.Exists ||
			got.Provenance != ProvenanceObserved ||
			got.ObservedAt == nil {
			t.Fatal("expected observed absence after removal")
		}

		if got.SizeBytes != nil || got.ModifiedAt != nil {
			t.Fatal("stale metadata retained after removal")
		}
	})

	t.Run("explicit_modification_time", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "timestamp.log")

		if err := os.WriteFile(path, []byte("abc"), 0600); err != nil {
			t.Fatal(err)
		}

		stamp := time.Date(
			2025, 6, 15, 12, 0, 0, 0, time.UTC,
		)

		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}

		got := requireNativeActivity(t, path, 3)

		if !got.ModifiedAt.Equal(stamp) {
			t.Fatal("explicit modification timestamp not preserved")
		}
	})
}
