package telemetry

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// ValidationError identifies an invalid contract field.
type ValidationError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s (%s)", e.Field, e.Message, e.Code)
}

type validator struct {
	errors []ValidationError
}

func (v *validator) add(field, code, message string) {
	v.errors = append(v.errors, ValidationError{
		Field:   field,
		Code:    code,
		Message: message,
	})
}

func validateTimestamp(v *validator, field string, at time.Time) {
	if at.IsZero() {
		v.add(field, "invalid_timestamp", "timestamp must not be zero")
		return
	}

	_, offset := at.Zone()
	if offset != 0 {
		v.add(field, "non_utc_timestamp", "timestamp must use UTC offset")
	}

	year := at.UTC().Year()
	if year < 0 || year > 9999 {
		v.add(field, "invalid_timestamp", "timestamp year must be between 0000 and 9999 in UTC")
	}
}

func validateMeasurement[T any](
	v *validator,
	field string,
	m Measurement[T],
	check func(*validator, string, T),
) {
	switch m.Provenance {
	case ProvenanceUnavailable:
		if m.Value != nil {
			v.add(field+".value", "unexpected_value",
				"unavailable measurement must not contain a value")
		}

	case ProvenanceObserved, ProvenanceDerived, ProvenanceEstimated:
		if m.Value == nil {
			v.add(field+".value", "missing_value",
				"available measurement requires a value")
		}

		if strings.TrimSpace(m.Source) == "" {
			v.add(field+".source", "missing_source",
				"available measurement requires a source")
		}

		if m.ObservedAt == nil {
			v.add(field+".observed_at", "missing_timestamp",
				"available measurement requires a timestamp")
		}

		if m.Provenance == ProvenanceDerived ||
			m.Provenance == ProvenanceEstimated {
			if strings.TrimSpace(m.Basis) == "" {
				v.add(field+".basis", "missing_basis",
					"derived or estimated measurement requires a basis")
			}
		}

	default:
		v.add(field+".provenance", "invalid_provenance",
			"unrecognized provenance classification")
	}

	if m.ObservedAt != nil {
		validateTimestamp(v, field+".observed_at", *m.ObservedAt)
	}

	if m.Value != nil && check != nil {
		check(v, field+".value", *m.Value)
	}
}

func validateString(v *validator, field, value string) {
	if strings.TrimSpace(value) == "" {
		v.add(field, "empty_value", "value must not be empty")
	}
}

func validateNonnegativeInt(v *validator, field string, value int64) {
	if value < 0 {
		v.add(field, "negative_value", "value must not be negative")
	}
}

func validatePositiveInt(v *validator, field string, value int64) {
	if value <= 0 {
		v.add(field, "nonpositive_value", "value must be positive")
	}
}

func validateNonnegativeFloat(v *validator, field string, value float64) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		v.add(field, "nonfinite_value", "value must be finite")
		return
	}

	if value < 0 {
		v.add(field, "negative_value", "value must not be negative")
	}
}

func validatePercentage(v *validator, field string, value float64) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		v.add(field, "nonfinite_value", "percentage must be finite")
		return
	}

	if value < 0 || value > 100 {
		v.add(field, "invalid_percentage",
			"percentage must be between 0 and 100")
	}
}

func validateScope(v *validator, field string, value ConsumptionScope) {
	switch value {
	case ScopeRequest, ScopeTask, ScopeSession, ScopeAccount, ScopeUnknown:
	default:
		v.add(field, "invalid_scope", "unrecognized consumption scope")
	}
}

func validateWindowKind(v *validator, field string, value QuotaWindowKind) {
	switch value {
	case WindowRolling, WindowDaily, WindowWeekly, WindowMonthly,
		WindowOther, WindowUnknown:
	default:
		v.add(field, "invalid_window_kind", "unrecognized quota window kind")
	}
}

func validateIdentity(v *validator, identity Identity) {
	validateMeasurement(v, "identity.host", identity.Host, validateString)
	validateMeasurement(v, "identity.provider", identity.Provider, validateString)
	validateMeasurement(v, "identity.model", identity.Model, validateString)
	validateMeasurement(v, "identity.session_id", identity.SessionID, validateString)
}

func validateReasoning(v *validator, reasoning Reasoning) {
	validateMeasurement(v, "reasoning.requested", reasoning.Requested, validateString)
	validateMeasurement(v, "reasoning.effective", reasoning.Effective, validateString)
}

func validateContext(v *validator, context ContextOccupancy) {
	validateMeasurement(v, "context.occupied_tokens",
		context.OccupiedTokens, validateNonnegativeInt)

	validateMeasurement(v, "context.capacity_tokens",
		context.CapacityTokens, validatePositiveInt)

	validateMeasurement(v, "context.percentage",
		context.Percentage, validatePercentage)
}

func validateTokens(v *validator, records []TokenConsumption) {
	for i, record := range records {
		field := fmt.Sprintf("tokens[%d]", i)

		validateMeasurement(v, field+".scope", record.Scope, validateScope)
		validateMeasurement(v, field+".scope_id", record.ScopeID, validateString)
		validateMeasurement(v, field+".input", record.Input, validateNonnegativeInt)
		validateMeasurement(v, field+".cached_input", record.CachedInput, validateNonnegativeInt)
		validateMeasurement(v, field+".uncached_input", record.UncachedInput, validateNonnegativeInt)
		validateMeasurement(v, field+".output", record.Output, validateNonnegativeInt)
		validateMeasurement(v, field+".total", record.Total, validateNonnegativeInt)
	}
}

func validateQuotas(v *validator, records []QuotaWindow) {
	for i, record := range records {
		field := fmt.Sprintf("quotas[%d]", i)

		validateMeasurement(v, field+".id", record.ID, validateString)
		validateMeasurement(v, field+".kind", record.Kind, validateWindowKind)
		validateMeasurement(v, field+".unit", record.Unit, validateString)
		validateMeasurement(v, field+".remaining", record.Remaining, validateNonnegativeFloat)
		validateMeasurement(v, field+".limit", record.Limit, validateNonnegativeFloat)
		validateMeasurement(v, field+".remaining_percentage", record.RemainingPct, validatePercentage)
		validateMeasurement(v, field+".duration_seconds", record.DurationSeconds, validatePositiveInt)
		validateMeasurement(v, field+".resets_at", record.ResetsAt, validateTimestamp)
	}
}

func validateExecution(v *validator, execution ExecutionObservation) {
	validateMeasurement(v, "execution.activity", execution.Activity, validateString)
	validateMeasurement(v, "execution.pending_approvals",
		execution.PendingApprovals, validateNonnegativeInt)
	validateMeasurement(v, "execution.rate_limited", execution.RateLimited, nil)
	validateMeasurement(v, "execution.tool_interrupted", execution.ToolInterrupted, nil)
}

func validateIssues(v *validator, issues []ObservationIssue) {
	for i, issue := range issues {
		field := fmt.Sprintf("issues[%d]", i)

		validateString(v, field+".source", issue.Source)
		validateString(v, field+".code", issue.Code)
		validateString(v, field+".message", issue.Message)
	}
}

// Validate checks the portable observation contract without
// modifying the observation, collecting data, or inferring values.
//
// Measurements from different sources or timestamps are not
// assumed to be directly comparable or arithmetically additive.
func Validate(observation Observation) []ValidationError {
	v := validator{
		errors: []ValidationError{},
	}

	validateTimestamp(&v, "observed_at", observation.ObservedAt)
	validateIdentity(&v, observation.Identity)
	validateReasoning(&v, observation.Reasoning)
	validateContext(&v, observation.Context)
	validateTokens(&v, observation.Tokens)
	validateQuotas(&v, observation.Quotas)
	validateExecution(&v, observation.Execution)
	validateIssues(&v, observation.Issues)

	return v.errors
}
