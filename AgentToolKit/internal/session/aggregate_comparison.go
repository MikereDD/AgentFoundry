package session

import (
	"strings"
	"time"
)

type ComparisonContextState string

const (
	ContextCompatible   ComparisonContextState = "compatible"
	ContextIncompatible ComparisonContextState = "incompatible"
	ContextUnverified   ComparisonContextState = "unverified"
)

// ComparisonContext carries an explicit caller assertion.
// It is not independently authenticated by this package.
type ComparisonContext struct {
	CommonExecutionContext bool
}

// ObservationComparison contains independent comparisons.
// It does not establish agent productivity or task completion.
type ObservationComparison struct {
	EarlierRequestedPID   int                    `json:"earlier_requested_pid"`
	LaterRequestedPID     int                    `json:"later_requested_pid"`
	EarlierObservedAt     *time.Time             `json:"earlier_observed_at"`
	LaterObservedAt       *time.Time             `json:"later_observed_at"`
	Context               ComparisonContextState `json:"context"`
	CommonContextAsserted bool                   `json:"common_context_asserted"`
	Provenance            Provenance             `json:"provenance"`
	Process               *ProcessComparison     `json:"process"`
	Activity              []ActivityComparison   `json:"activity"`
	EarlierOnlyPaths      []string               `json:"earlier_only_paths"`
	LaterOnlyPaths        []string               `json:"later_only_paths"`
	Issues                []ObservationIssue     `json:"issues"`
}

// CompareObservations performs no external operations.
// Context compatibility is not proof of machine identity.
// The caller must establish a common host, process namespace,
// filesystem namespace and relative-path resolution context.
func CompareObservations(
	earlier, later Observation,
	context ComparisonContext,
) ObservationComparison {
	result := ObservationComparison{
		EarlierRequestedPID:   earlier.RequestedPID,
		LaterRequestedPID:     later.RequestedPID,
		EarlierObservedAt:     comparisonTime(&earlier.ObservedAt),
		LaterObservedAt:       comparisonTime(&later.ObservedAt),
		Context:               ContextUnverified,
		CommonContextAsserted: context.CommonExecutionContext,
		Provenance:            ProvenanceUnavailable,
		Activity:              []ActivityComparison{},
		EarlierOnlyPaths:      []string{},
		LaterOnlyPaths:        []string{},
		Issues:                []ObservationIssue{},
	}

	if earlier.RequestedPID <= 0 ||
		earlier.RequestedPID > 2147483647 ||
		later.RequestedPID <= 0 ||
		later.RequestedPID > 2147483647 {
		appendComparisonIssue(
			&result,
			"invalid_requested_pid",
			"Both requested process identifiers must be valid.",
		)
		return result
	}

	if earlier.RequestedPID != later.RequestedPID {
		result.Context = ContextIncompatible
		appendComparisonIssue(
			&result,
			"requested_pid_mismatch",
			"Observations target different process identifiers.",
		)
		return result
	}

	if result.EarlierObservedAt == nil ||
		result.LaterObservedAt == nil {
		appendComparisonIssue(
			&result,
			"observation_time_unavailable",
			"Both aggregate observation timestamps are required.",
		)
		return result
	}

	if !result.LaterObservedAt.After(*result.EarlierObservedAt) {
		appendComparisonIssue(
			&result,
			"invalid_observation_order",
			"Later observation must follow the earlier observation.",
		)
		return result
	}

	if !validateComparisonContext(&result, earlier, later) {
		return result
	}

	if !context.CommonExecutionContext {
		appendComparisonIssue(
			&result,
			"execution_context_unverified",
			"A common execution context has not been established by the caller.",
		)
		return result
	}

	result.Provenance = ProvenanceDerived

	compareAggregateProcess(&result, earlier, later)
	compareAggregateActivity(&result, earlier, later)

	return result
}

func appendComparisonIssue(
	result *ObservationComparison,
	code, message string,
) {
	result.Issues = append(result.Issues, ObservationIssue{
		Source:  "observation_comparison",
		Code:    code,
		Message: message,
	})
}

func validateComparisonContext(
	result *ObservationComparison,
	earlier, later Observation,
) bool {
	if earlier.System == nil || later.System == nil {
		appendComparisonIssue(
			result,
			"host_context_unavailable",
			"Both system observations are required.",
		)
		return false
	}

	a := earlier.System
	b := later.System

	pairs := [][2]string{
		{a.Hostname, b.Hostname},
		{a.OS, b.OS},
		{a.Architecture, b.Architecture},
	}

	incomplete := a.ObservedAt.IsZero() ||
		b.ObservedAt.IsZero()

	for _, pair := range pairs {
		if strings.TrimSpace(pair[0]) == "" ||
			strings.TrimSpace(pair[1]) == "" {
			incomplete = true
			continue
		}

		if pair[0] != pair[1] {
			result.Context = ContextIncompatible
			appendComparisonIssue(
				result,
				"host_context_mismatch",
				"Observed host metadata conflicts.",
			)
			return false
		}
	}

	if incomplete {
		appendComparisonIssue(
			result,
			"host_context_unavailable",
			"Host context metadata is incomplete.",
		)
		return false
	}

	result.Context = ContextCompatible
	return true
}

func compareAggregateProcess(
	result *ObservationComparison,
	earlier, later Observation,
) {
	if earlier.Process == nil || later.Process == nil {
		appendComparisonIssue(
			result,
			"process_comparison_unavailable",
			"Both process observations are required.",
		)
		return
	}

	if earlier.Process.PID != earlier.RequestedPID ||
		later.Process.PID != later.RequestedPID {
		appendComparisonIssue(
			result,
			"process_identity_mismatch",
			"Process metadata does not match the requested identifier.",
		)
		return
	}

	comparison := CompareProcess(
		*earlier.Process,
		*later.Process,
	)

	result.Process = &comparison
}

func compareAggregateActivity(
	result *ObservationComparison,
	earlier, later Observation,
) {
	earlierIndex, earlierInvalid := indexComparisonActivity(
		earlier.Activity,
	)

	laterIndex, laterInvalid := indexComparisonActivity(
		later.Activity,
	)

	reported := make(map[string]bool)

	reportInvalid := func(path string) {
		if reported[path] {
			return
		}

		reported[path] = true

		appendComparisonIssue(
			result,
			"invalid_activity_inventory",
			"Invalid or duplicate activity path: "+path,
		)
	}

	for _, info := range earlier.Activity {
		path := info.Path

		if earlierInvalid[path] || laterInvalid[path] {
			reportInvalid(path)
			continue
		}

		after, exists := laterIndex[path]

		if !exists {
			result.EarlierOnlyPaths = append(
				result.EarlierOnlyPaths, path,
			)
			continue
		}

		result.Activity = append(
			result.Activity,
			CompareActivity(info, after),
		)
	}

	for _, info := range later.Activity {
		path := info.Path

		if earlierInvalid[path] || laterInvalid[path] {
			reportInvalid(path)
			continue
		}

		if _, exists := earlierIndex[path]; !exists {
			result.LaterOnlyPaths = append(
				result.LaterOnlyPaths, path,
			)
		}
	}

	if len(result.EarlierOnlyPaths) > 0 ||
		len(result.LaterOnlyPaths) > 0 {
		appendComparisonIssue(
			result,
			"activity_inventory_mismatch",
			"Some selected paths were not observed in both collections.",
		)
	}
}

func indexComparisonActivity(
	observations []ActivityObservation,
) (map[string]ActivityObservation, map[string]bool) {
	index := make(map[string]ActivityObservation)
	invalid := make(map[string]bool)

	for _, info := range observations {
		path := info.Path

		if strings.TrimSpace(path) == "" ||
			strings.ContainsRune(path, '\x00') {
			invalid[path] = true
			continue
		}

		if _, exists := index[path]; exists {
			invalid[path] = true
			continue
		}

		index[path] = info
	}

	return index, invalid
}
