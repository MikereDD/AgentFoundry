package session

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

// ActivityCollector observes metadata without reading
// file contents or modifying the selected source.
type ActivityCollector interface {
	CollectActivity(path string) (ActivityObservation, error)
}

// FileActivityCollector observes explicitly selected
// filesystem paths using standard-library metadata queries.
type FileActivityCollector struct{}

var _ ActivityCollector = FileActivityCollector{}

type activityOps struct {
	stat func(string) (fs.FileInfo, error)
	now  func() time.Time
}

func (FileActivityCollector) CollectActivity(
	path string,
) (ActivityObservation, error) {
	return collectActivityWithOps(path, activityOps{
		stat: os.Stat,
		now:  time.Now,
	})
}

func collectActivityWithOps(
	path string,
	ops activityOps,
) (ActivityObservation, error) {
	if !utf8.ValidString(path) {
		return ActivityObservation{Provenance: ProvenanceUnavailable}, fmt.Errorf("activity path must be valid UTF-8")
	}

	result := ActivityObservation{
		Path:       path,
		Provenance: ProvenanceUnavailable,
	}

	if strings.TrimSpace(path) == "" ||
		strings.ContainsRune(path, '\x00') {
		return result, fmt.Errorf("invalid activity path")
	}

	info, err := ops.stat(path)

	observed := ops.now().UTC()
	result.ObservedAt = &observed

	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			exists := false
			result.Exists = &exists
			result.Provenance = ProvenanceObserved
			return result, nil
		}

		return result, fmt.Errorf(
			"activity metadata query failed: %w", err,
		)
	}

	if info == nil {
		return result, fmt.Errorf(
			"activity metadata unavailable",
		)
	}

	exists := true
	result.Exists = &exists
	result.Provenance = ProvenanceObserved

	if !info.Mode().IsRegular() {
		return result, fmt.Errorf(
			"activity source is not a regular file",
		)
	}

	size := info.Size()
	modified := info.ModTime().UTC()

	if size < 0 {
		return result, fmt.Errorf(
			"invalid activity file size",
		)
	}

	result.SizeBytes = &size
	result.ModifiedAt = &modified

	return result, nil
}
