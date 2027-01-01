package session

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"agentfoundry.local/agenttoolkit/internal/platform"
)

// ObservationRequest identifies explicitly selected sources.
type ObservationRequest struct {
	PID           int
	ActivityPaths []string
}

// ObservationCollector composes independent read-only collectors.
// It does not interpret observations as a session health verdict.
type ObservationCollector struct {
	System   func() (platform.SystemInfo, error)
	Process  platform.ProcessCollector
	Activity ActivityCollector
	Now      func() time.Time
}

// Collect validates the complete request before querying any source.
// Source failures are recorded independently in the observation.
// Returned errors indicate invalid requests or collector configuration.
func (c ObservationCollector) Collect(
	request ObservationRequest,
) (Observation, error) {
	if err := validateObservationRequest(request); err != nil {
		return Observation{}, err
	}

	if c.System == nil || c.Process == nil || c.Now == nil {
		return Observation{}, fmt.Errorf(
			"required observation collector unavailable",
		)
	}

	if len(request.ActivityPaths) > 0 && c.Activity == nil {
		return Observation{}, fmt.Errorf(
			"activity collector unavailable",
		)
	}

	initialized := c.Now().UTC()

	if initialized.IsZero() {
		return Observation{}, fmt.Errorf(
			"observation initialization timestamp unavailable",
		)
	}

	result := NewObservation(request.PID, initialized)

	collectSystemObservation(&result, c.System)
	collectProcessObservation(&result, c.Process)

	for _, path := range request.ActivityPaths {
		collectActivityObservation(&result, c.Activity, path)
	}

	return result, nil
}

func validateObservationRequest(
	request ObservationRequest,
) error {
	if request.PID <= 0 || request.PID > 2147483647 {
		return fmt.Errorf("invalid requested process identifier")
	}

	seen := make(map[string]struct{}, len(request.ActivityPaths))

	for _, path := range request.ActivityPaths {
		if !utf8.ValidString(path) {
			return fmt.Errorf("activity path must be valid UTF-8")
		}
		if strings.TrimSpace(path) == "" ||
			strings.ContainsRune(path, '\x00') {
			return fmt.Errorf("invalid activity path")
		}

		if _, exists := seen[path]; exists {
			return fmt.Errorf("duplicate activity path")
		}

		seen[path] = struct{}{}
	}

	return nil
}

func appendObservationIssue(
	result *Observation,
	source, code, message string,
) {
	result.Issues = append(result.Issues, ObservationIssue{
		Source:  source,
		Code:    code,
		Message: message,
	})
}

func collectSystemObservation(
	result *Observation,
	collector func() (platform.SystemInfo, error),
) {
	info, err := collector()

	if err != nil {
		appendObservationIssue(
			result, "system",
			"system_collection_failed", err.Error(),
		)
		return
	}

	if info.ObservedAt.IsZero() ||
		strings.TrimSpace(info.Hostname) == "" ||
		strings.TrimSpace(info.OS) == "" ||
		strings.TrimSpace(info.Architecture) == "" ||
		strings.TrimSpace(info.GoVersion) == "" ||
		info.LogicalCPUsAvailable <= 0 ||
		info.PID <= 0 {
		appendObservationIssue(
			result, "system",
			"invalid_system_observation",
			"System collector returned incomplete or invalid metadata.",
		)
		return
	}

	info.ObservedAt = info.ObservedAt.UTC()
	result.System = &info
}

func collectProcessObservation(
	result *Observation,
	collector platform.ProcessCollector,
) {
	info, err := collector.CollectProcess(result.RequestedPID)
	info, nameErr := platform.RepresentProcessName(info)
	err = errors.Join(err, nameErr)
	if errors.Is(err, platform.ErrProcessNameRepresentation) {
		appendObservationIssue(result, "process.name", "representation_loss",
			platform.ErrProcessNameRepresentation.Error())
	}

	if err != nil {
		appendObservationIssue(
			result, "process",
			"process_collection_failed", err.Error(),
		)
	}

	if info.PID != result.RequestedPID {
		appendObservationIssue(
			result, "process",
			"process_identity_mismatch",
			"Collector returned an unexpected process identifier.",
		)
		return
	}

	if info.ObservedAt.IsZero() {
		appendObservationIssue(
			result, "process",
			"process_timestamp_unavailable",
			"Process observation timestamp is unavailable.",
		)
		return
	}

	if invalidProcessComparisonMetadata(info) {
		appendObservationIssue(
			result, "process",
			"invalid_process_observation",
			"Process collector returned inconsistent metadata.",
		)
		return
	}

	info.ObservedAt = info.ObservedAt.UTC()
	info.Exists = copyProcessExistence(info.Exists)
	info.ParentPID = copyObservationValue(info.ParentPID)
	info.Name = copyObservationValue(info.Name)
	info.StartedAt = comparisonTime(info.StartedAt)
	info.ElapsedMS = copyObservationValue(info.ElapsedMS)

	result.Process = &info

	if info.Exists == nil {
		appendObservationIssue(
			result, "process",
			"process_existence_unavailable",
			"Process existence could not be established.",
		)
		return
	}

	if !*info.Exists {
		return
	}

	if info.ParentPID == nil ||
		info.Name == nil ||
		info.StartedAt == nil ||
		info.ElapsedMS == nil {
		appendObservationIssue(
			result, "process",
			"process_metadata_incomplete",
			"Some process metadata is unavailable.",
		)
	}
}

func collectActivityObservation(
	result *Observation,
	collector ActivityCollector,
	path string,
) {
	info, err := collector.CollectActivity(path)

	source := "activity:" + path

	unavailable := ActivityObservation{
		Path:       path,
		Provenance: ProvenanceUnavailable,
	}

	if err != nil {
		appendObservationIssue(
			result, source,
			"activity_collection_failed", err.Error(),
		)
	}

	if info.Path != path {
		appendObservationIssue(
			result, source,
			"activity_identity_mismatch",
			"Collector returned an unexpected activity path.",
		)
		result.Activity = append(result.Activity, unavailable)
		return
	}

	info.ObservedAt = comparisonTime(info.ObservedAt)

	if info.ObservedAt == nil {
		appendObservationIssue(
			result, source,
			"activity_timestamp_unavailable",
			"Activity observation timestamp is unavailable.",
		)
		result.Activity = append(result.Activity, unavailable)
		return
	}

	invalid := invalidActivityMetadata(info)

	switch info.Provenance {
	case ProvenanceObserved:
		invalid = invalid || info.Exists == nil

	case ProvenanceUnavailable:
		invalid = invalid ||
			info.Exists != nil ||
			info.SizeBytes != nil ||
			info.ModifiedAt != nil

	default:
		invalid = true
	}

	if invalid {
		appendObservationIssue(
			result, source,
			"invalid_activity_observation",
			"Activity collector returned inconsistent metadata.",
		)
		result.Activity = append(result.Activity, unavailable)
		return
	}

	info.Exists = copyObservationValue(info.Exists)
	info.SizeBytes = copyObservationValue(info.SizeBytes)
	info.ModifiedAt = comparisonTime(info.ModifiedAt)

	result.Activity = append(result.Activity, info)

	if info.Exists == nil {
		appendObservationIssue(
			result, source,
			"activity_existence_unavailable",
			"Activity source existence could not be established.",
		)
		return
	}

	if *info.Exists &&
		(info.SizeBytes == nil || info.ModifiedAt == nil) {
		appendObservationIssue(
			result, source,
			"activity_metadata_incomplete",
			"Some activity metadata is unavailable.",
		)
	}
}

func copyObservationValue[T any](value *T) *T {
	if value == nil {
		return nil
	}

	copied := *value
	return &copied
}
