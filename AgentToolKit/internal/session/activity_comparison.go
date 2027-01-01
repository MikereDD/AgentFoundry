package session

import "time"

type ActivityComparisonState string

const (
	ActivityNotComparable ActivityComparisonState = "not_comparable"
	ActivityIndeterminate ActivityComparisonState = "indeterminate"
	ActivityAppeared      ActivityComparisonState = "appeared"
	ActivityDisappeared   ActivityComparisonState = "disappeared"
	ActivityStillAbsent   ActivityComparisonState = "still_absent"
	ActivityStillPresent  ActivityComparisonState = "still_present"
)

// ActivityComparison describes differences between observations.
// It does not establish continuous file identity or agent progress.
type ActivityComparison struct {
	Path              string                  `json:"path"`
	EarlierObservedAt *time.Time              `json:"earlier_observed_at"`
	LaterObservedAt   *time.Time              `json:"later_observed_at"`
	Provenance        Provenance              `json:"provenance"`
	State             ActivityComparisonState `json:"state"`
	SizeDeltaBytes    *int64                  `json:"size_delta_bytes"`
	ModifiedAtChanged *bool                   `json:"modified_at_changed"`
	MetadataChanged   *bool                   `json:"metadata_changed"`
	Issues            []ObservationIssue      `json:"issues"`
}

// CompareActivity compares observations of the same selected path.
// The caller must establish a common host and observation context.
// No filesystem queries or session operations are performed.
func CompareActivity(
	earlier, later ActivityObservation,
) ActivityComparison {
	result := ActivityComparison{
		Path:              earlier.Path,
		EarlierObservedAt: comparisonTime(earlier.ObservedAt),
		LaterObservedAt:   comparisonTime(later.ObservedAt),
		Provenance:        ProvenanceUnavailable,
		State:             ActivityNotComparable,
		Issues:            []ObservationIssue{},
	}

	addIssue := func(code, message string) {
		result.Issues = append(result.Issues, ObservationIssue{
			Source:  "activity_comparison",
			Code:    code,
			Message: message,
		})
	}

	if earlier.Path == "" || earlier.Path != later.Path {
		addIssue(
			"path_mismatch",
			"Observations do not identify the same selected path.",
		)
		return result
	}

	if result.EarlierObservedAt == nil ||
		result.LaterObservedAt == nil {
		addIssue(
			"observation_time_unavailable",
			"Both observation timestamps are required.",
		)
		return result
	}

	if !result.LaterObservedAt.After(*result.EarlierObservedAt) {
		addIssue(
			"invalid_observation_order",
			"Later observation must follow the earlier observation.",
		)
		return result
	}

	result.State = ActivityIndeterminate

	if earlier.Provenance != ProvenanceObserved ||
		later.Provenance != ProvenanceObserved ||
		earlier.Exists == nil ||
		later.Exists == nil {
		addIssue(
			"existence_unavailable",
			"Observed existence is required for both sources.",
		)
		return result
	}

	if invalidActivityMetadata(earlier) ||
		invalidActivityMetadata(later) {
		addIssue(
			"invalid_activity_metadata",
			"An observation contains inconsistent metadata.",
		)
		return result
	}

	result.Provenance = ProvenanceDerived

	before := *earlier.Exists
	after := *later.Exists

	switch {
	case !before && after:
		result.State = ActivityAppeared
		changed := true
		result.MetadataChanged = &changed
		return result

	case before && !after:
		result.State = ActivityDisappeared
		changed := true
		result.MetadataChanged = &changed
		return result

	case !before && !after:
		result.State = ActivityStillAbsent
		changed := false
		result.MetadataChanged = &changed
		return result
	}

	result.State = ActivityStillPresent

	if earlier.SizeBytes != nil && later.SizeBytes != nil {
		delta := *later.SizeBytes - *earlier.SizeBytes
		result.SizeDeltaBytes = &delta
	} else {
		addIssue(
			"size_comparison_unavailable",
			"Both observed file sizes are required.",
		)
	}

	if comparisonTime(earlier.ModifiedAt) != nil &&
		comparisonTime(later.ModifiedAt) != nil {
		changed := !earlier.ModifiedAt.Equal(*later.ModifiedAt)
		result.ModifiedAtChanged = &changed
	} else {
		addIssue(
			"modification_time_comparison_unavailable",
			"Both modification timestamps are required.",
		)
	}

	sizeChanged := result.SizeDeltaBytes != nil &&
		*result.SizeDeltaBytes != 0

	timeChanged := result.ModifiedAtChanged != nil &&
		*result.ModifiedAtChanged

	switch {
	case sizeChanged || timeChanged:
		changed := true
		result.MetadataChanged = &changed

	case result.SizeDeltaBytes != nil &&
		result.ModifiedAtChanged != nil:
		changed := false
		result.MetadataChanged = &changed
	}

	return result
}

func comparisonTime(value *time.Time) *time.Time {
	if value == nil || value.IsZero() {
		return nil
	}

	normalized := value.UTC()
	return &normalized
}

func invalidActivityMetadata(value ActivityObservation) bool {
	if value.Exists == nil {
		return false
	}

	if !*value.Exists {
		return value.SizeBytes != nil || value.ModifiedAt != nil
	}

	return value.SizeBytes != nil && *value.SizeBytes < 0
}
