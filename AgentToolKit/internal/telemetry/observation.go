package telemetry

import "time"

// Provenance describes how a measurement was established.
type Provenance string

const (
	ProvenanceObserved    Provenance = "observed"
	ProvenanceDerived     Provenance = "derived"
	ProvenanceEstimated   Provenance = "estimated"
	ProvenanceUnavailable Provenance = "unavailable"
)

// Measurement preserves a value and its individual provenance.
// A nil value is distinct from a legitimate zero value.
// Observed values describe what a source reported, not
// independently authenticated facts.
type Measurement[T any] struct {
	Value      *T         `json:"value"`
	Provenance Provenance `json:"provenance"`
	Source     string     `json:"source"`
	ObservedAt *time.Time `json:"observed_at"`
	Basis      string     `json:"basis,omitempty"`
}

// Identity separates the agent host from the model provider.
type Identity struct {
	Host      Measurement[string] `json:"host"`
	Provider  Measurement[string] `json:"provider"`
	Model     Measurement[string] `json:"model"`
	SessionID Measurement[string] `json:"session_id"`
}

// Reasoning preserves requested and reported effective settings.
type Reasoning struct {
	Requested Measurement[string] `json:"requested"`
	Effective Measurement[string] `json:"effective"`
}

// ContextOccupancy describes context usage, not cumulative
// token consumption.
type ContextOccupancy struct {
	OccupiedTokens Measurement[int64]   `json:"occupied_tokens"`
	CapacityTokens Measurement[int64]   `json:"capacity_tokens"`
	Percentage     Measurement[float64] `json:"percentage"`
}

// ConsumptionScope identifies the measurement boundary.
type ConsumptionScope string

const (
	ScopeRequest ConsumptionScope = "request"
	ScopeTask    ConsumptionScope = "task"
	ScopeSession ConsumptionScope = "session"
	ScopeAccount ConsumptionScope = "account"
	ScopeUnknown ConsumptionScope = "unknown"
)

// TokenConsumption preserves reported token measurements.
// Fields are not assumed to be additive across providers.
type TokenConsumption struct {
	Scope         Measurement[ConsumptionScope] `json:"scope"`
	ScopeID       Measurement[string]           `json:"scope_id"`
	Input         Measurement[int64]            `json:"input"`
	CachedInput   Measurement[int64]            `json:"cached_input"`
	UncachedInput Measurement[int64]            `json:"uncached_input"`
	Output        Measurement[int64]            `json:"output"`
	Total         Measurement[int64]            `json:"total"`
}

// QuotaWindowKind identifies a reported allowance window.
type QuotaWindowKind string

const (
	WindowRolling QuotaWindowKind = "rolling"
	WindowDaily   QuotaWindowKind = "daily"
	WindowWeekly  QuotaWindowKind = "weekly"
	WindowMonthly QuotaWindowKind = "monthly"
	WindowOther   QuotaWindowKind = "other"
	WindowUnknown QuotaWindowKind = "unknown"
)

// QuotaWindow preserves provider-reported allowance information.
// Remaining percentages are never interpreted as token counts.
type QuotaWindow struct {
	ID              Measurement[string]          `json:"id"`
	Kind            Measurement[QuotaWindowKind] `json:"kind"`
	Unit            Measurement[string]          `json:"unit"`
	Remaining       Measurement[float64]         `json:"remaining"`
	Limit           Measurement[float64]         `json:"limit"`
	RemainingPct    Measurement[float64]         `json:"remaining_percentage"`
	DurationSeconds Measurement[int64]           `json:"duration_seconds"`
	ResetsAt        Measurement[time.Time]       `json:"resets_at"`
}

// ExecutionObservation describes reported execution conditions.
// It does not establish productivity or authorize intervention.
type ExecutionObservation struct {
	Activity         Measurement[string] `json:"activity"`
	PendingApprovals Measurement[int64]  `json:"pending_approvals"`
	RateLimited      Measurement[bool]   `json:"rate_limited"`
	ToolInterrupted  Measurement[bool]   `json:"tool_interrupted"`
}

// ObservationIssue describes a collection or validation limitation.
type ObservationIssue struct {
	Source  string `json:"source"`
	Code    string `json:"code"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

// Observation aggregates independent telemetry measurements.
// Individual measurement timestamps need not be simultaneous.
type Observation struct {
	ObservedAt time.Time            `json:"observed_at"`
	Identity   Identity             `json:"identity"`
	Reasoning  Reasoning            `json:"reasoning"`
	Context    ContextOccupancy     `json:"context"`
	Tokens     []TokenConsumption   `json:"tokens"`
	Quotas     []QuotaWindow        `json:"quotas"`
	Execution  ExecutionObservation `json:"execution"`
	Issues     []ObservationIssue   `json:"issues"`
}

// Unavailable constructs an explicitly unavailable measurement.
func Unavailable[T any](source string) Measurement[T] {
	return Measurement[T]{
		Provenance: ProvenanceUnavailable,
		Source:     source,
	}
}

// NewObservation initializes an observation without inventing
// values or source collection timestamps.
func NewObservation(at time.Time) Observation {
	return Observation{
		ObservedAt: at.UTC(),
		Identity: Identity{
			Host:      Unavailable[string](""),
			Provider:  Unavailable[string](""),
			Model:     Unavailable[string](""),
			SessionID: Unavailable[string](""),
		},
		Reasoning: Reasoning{
			Requested: Unavailable[string](""),
			Effective: Unavailable[string](""),
		},
		Context: ContextOccupancy{
			OccupiedTokens: Unavailable[int64](""),
			CapacityTokens: Unavailable[int64](""),
			Percentage:     Unavailable[float64](""),
		},
		Tokens: []TokenConsumption{},
		Quotas: []QuotaWindow{},
		Execution: ExecutionObservation{
			Activity:         Unavailable[string](""),
			PendingApprovals: Unavailable[int64](""),
			RateLimited:      Unavailable[bool](""),
			ToolInterrupted:  Unavailable[bool](""),
		},
		Issues: []ObservationIssue{},
	}
}
