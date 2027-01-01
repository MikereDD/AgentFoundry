package session

import (
	"time"

	"agentfoundry.local/agenttoolkit/internal/platform"
)

type Provenance string

const (
	ProvenanceObserved    Provenance = "observed"
	ProvenanceDerived     Provenance = "derived"
	ProvenanceUnavailable Provenance = "unavailable"
)

// ObservationIssue describes a limitation or failure
// affecting a specific observation source.
type ObservationIssue struct {
	Source  string `json:"source"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ActivityObservation describes filesystem metadata,
// not the semantic activity of an agent.
type ActivityObservation struct {
	Path       string     `json:"path"`
	ObservedAt *time.Time `json:"observed_at"`
	Provenance Provenance `json:"provenance"`
	Exists     *bool      `json:"exists"`
	SizeBytes  *int64     `json:"size_bytes"`
	ModifiedAt *time.Time `json:"modified_at"`
}

// Observation aggregates independent observations.
// Collection timestamps need not be simultaneous.
type Observation struct {
	ObservedAt   time.Time             `json:"observed_at"`
	RequestedPID int                   `json:"requested_pid"`
	System       *platform.SystemInfo  `json:"system"`
	Process      *platform.ProcessInfo `json:"process"`
	Activity     []ActivityObservation `json:"activity"`
	Issues       []ObservationIssue    `json:"issues"`
}

// NewObservation initializes an empty observation.
// Its timestamp represents initialization, not the
// collection time of any individual source.
func NewObservation(pid int, observedAt time.Time) Observation {
	return Observation{
		ObservedAt:   observedAt.UTC(),
		RequestedPID: pid,
		Activity:     []ActivityObservation{},
		Issues:       []ObservationIssue{},
	}
}
