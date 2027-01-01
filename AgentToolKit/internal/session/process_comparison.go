package session

import (
	"time"

	"agentfoundry.local/agenttoolkit/internal/platform"
)

type ProcessComparisonState string

const (
	ProcessNotComparable      ProcessComparisonState = "not_comparable"
	ProcessIndeterminate      ProcessComparisonState = "indeterminate"
	ProcessDifferentPID       ProcessComparisonState = "different_pid"
	ProcessIdentityMatched    ProcessComparisonState = "identity_matched"
	ProcessIdentityChanged    ProcessComparisonState = "identity_changed"
	ProcessIdentityUnverified ProcessComparisonState = "identity_unverified"
	ProcessAppeared           ProcessComparisonState = "appeared"
	ProcessDisappeared        ProcessComparisonState = "disappeared"
	ProcessStillAbsent        ProcessComparisonState = "still_absent"
)

// ProcessComparison describes differences between process observations.
// Matching identity does not establish uninterrupted execution,
// agent productivity, task completion, or session health.
type ProcessComparison struct {
	EarlierPID        int                    `json:"earlier_pid"`
	LaterPID          int                    `json:"later_pid"`
	EarlierObservedAt *time.Time             `json:"earlier_observed_at"`
	LaterObservedAt   *time.Time             `json:"later_observed_at"`
	EarlierExists     *bool                  `json:"earlier_exists"`
	LaterExists       *bool                  `json:"later_exists"`
	EarlierStartedAt  *time.Time             `json:"earlier_started_at"`
	LaterStartedAt    *time.Time             `json:"later_started_at"`
	Provenance        Provenance             `json:"provenance"`
	State             ProcessComparisonState `json:"state"`
	IdentityMatched   *bool                  `json:"identity_matched"`
	Issues            []ObservationIssue     `json:"issues"`
}

// CompareProcess compares two existing process observations.
// The caller must establish a common host and observation context.
// No native process queries or session operations are performed.
func CompareProcess(
	earlier, later platform.ProcessInfo,
) ProcessComparison {
	result := ProcessComparison{
		EarlierPID:        earlier.PID,
		LaterPID:          later.PID,
		EarlierObservedAt: comparisonTime(&earlier.ObservedAt),
		LaterObservedAt:   comparisonTime(&later.ObservedAt),
		EarlierExists:     copyProcessExistence(earlier.Exists),
		LaterExists:       copyProcessExistence(later.Exists),
		EarlierStartedAt:  comparisonTime(earlier.StartedAt),
		LaterStartedAt:    comparisonTime(later.StartedAt),
		Provenance:        ProvenanceUnavailable,
		State:             ProcessNotComparable,
		Issues:            []ObservationIssue{},
	}

	addIssue := func(code, message string) {
		result.Issues = append(result.Issues, ObservationIssue{
			Source:  "process_comparison",
			Code:    code,
			Message: message,
		})
	}

	if earlier.PID <= 0 || later.PID <= 0 ||
		earlier.PID > 2147483647 ||
		later.PID > 2147483647 {
		addIssue(
			"invalid_process_id",
			"Both process identifiers must be valid.",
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

	result.State = ProcessIndeterminate

	if invalidProcessComparisonMetadata(earlier) ||
		invalidProcessComparisonMetadata(later) {
		addIssue(
			"invalid_process_metadata",
			"A process observation contains inconsistent metadata.",
		)
		return result
	}

	if earlier.Exists == nil || later.Exists == nil {
		addIssue(
			"existence_unavailable",
			"Observed existence is required for both processes.",
		)
		return result
	}

	result.Provenance = ProvenanceDerived

	if earlier.PID != later.PID {
		result.State = ProcessDifferentPID

		if *earlier.Exists && *later.Exists {
			matched := false
			result.IdentityMatched = &matched
		}

		return result
	}

	before := *earlier.Exists
	after := *later.Exists

	switch {
	case !before && after:
		result.State = ProcessAppeared
		return result

	case before && !after:
		result.State = ProcessDisappeared
		return result

	case !before && !after:
		result.State = ProcessStillAbsent
		return result
	}

	if result.EarlierStartedAt == nil ||
		result.LaterStartedAt == nil {
		result.State = ProcessIdentityUnverified

		addIssue(
			"process_identity_unavailable",
			"Both creation timestamps are required to compare identity.",
		)

		return result
	}

	matched := result.EarlierStartedAt.Equal(
		*result.LaterStartedAt,
	)

	result.IdentityMatched = &matched

	if matched {
		result.State = ProcessIdentityMatched
	} else {
		result.State = ProcessIdentityChanged
	}

	return result
}

func copyProcessExistence(value *bool) *bool {
	if value == nil {
		return nil
	}

	copied := *value
	return &copied
}

func invalidProcessComparisonMetadata(
	value platform.ProcessInfo,
) bool {
	if value.Exists == nil || !*value.Exists {
		return value.ParentPID != nil ||
			value.Name != nil ||
			value.StartedAt != nil ||
			value.ElapsedMS != nil
	}

	if value.ParentPID != nil && *value.ParentPID < 0 {
		return true
	}

	if value.ElapsedMS != nil && *value.ElapsedMS < 0 {
		return true
	}

	started := comparisonTime(value.StartedAt)

	return started != nil &&
		started.After(value.ObservedAt)
}
