package telemetry

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
	"time"
)

func TestValidObservation(t *testing.T) {
	if errors := Validate(populatedObservation()); len(errors) != 0 {
		t.Fatalf("valid observation rejected: %v", errors)
	}
}

func TestValidationCases(t *testing.T) {
	cases := []struct {
		name  string
		edit  func(*Observation)
		field string
		code  string
	}{
		{
			"zero observation timestamp",
			func(o *Observation) { o.ObservedAt = time.Time{} },
			"observed_at", "invalid_timestamp",
		},
		{
			"non UTC observation timestamp",
			func(o *Observation) {
				o.ObservedAt = testTime().In(time.FixedZone("test", 3600))
			},
			"observed_at", "non_utc_timestamp",
		},
		{
			"unknown provenance",
			func(o *Observation) { o.Identity.Host.Provenance = "invented" },
			"identity.host.provenance", "invalid_provenance",
		},
		{
			"unavailable contains value",
			func(o *Observation) {
				o.Identity.Host.Provenance = ProvenanceUnavailable
			},
			"identity.host.value", "unexpected_value",
		},
		{
			"available missing value",
			func(o *Observation) { o.Identity.Host.Value = nil },
			"identity.host.value", "missing_value",
		},
		{
			"available missing source",
			func(o *Observation) { o.Identity.Host.Source = " " },
			"identity.host.source", "missing_source",
		},
		{
			"available missing timestamp",
			func(o *Observation) { o.Identity.Host.ObservedAt = nil },
			"identity.host.observed_at", "missing_timestamp",
		},
		{
			"zero measurement timestamp",
			func(o *Observation) {
				at := time.Time{}
				o.Identity.Host.ObservedAt = &at
			},
			"identity.host.observed_at", "invalid_timestamp",
		},
		{
			"non UTC measurement timestamp",
			func(o *Observation) {
				at := testTime().In(time.FixedZone("test", -3600))
				o.Identity.Host.ObservedAt = &at
			},
			"identity.host.observed_at", "non_utc_timestamp",
		},
		{
			"derived missing basis",
			func(o *Observation) {
				o.Context.Percentage.Provenance = ProvenanceDerived
			},
			"context.percentage.basis", "missing_basis",
		},
		{
			"estimated missing basis",
			func(o *Observation) {
				o.Context.Percentage.Provenance = ProvenanceEstimated
			},
			"context.percentage.basis", "missing_basis",
		},
		{
			"blank identity",
			func(o *Observation) { o.Identity.Model = observed(" ") },
			"identity.model.value", "empty_value",
		},
		{
			"blank reasoning",
			func(o *Observation) { o.Reasoning.Effective = observed("") },
			"reasoning.effective.value", "empty_value",
		},
		{
			"negative occupancy",
			func(o *Observation) {
				o.Context.OccupiedTokens = observed(int64(-1))
			},
			"context.occupied_tokens.value", "negative_value",
		},
		{
			"zero capacity",
			func(o *Observation) {
				o.Context.CapacityTokens = observed(int64(0))
			},
			"context.capacity_tokens.value", "nonpositive_value",
		},
		{
			"negative capacity",
			func(o *Observation) {
				o.Context.CapacityTokens = observed(int64(-1))
			},
			"context.capacity_tokens.value", "nonpositive_value",
		},
		{
			"negative percentage",
			func(o *Observation) {
				o.Context.Percentage = observed(float64(-0.1))
			},
			"context.percentage.value", "invalid_percentage",
		},
		{
			"percentage above maximum",
			func(o *Observation) {
				o.Context.Percentage = observed(float64(100.1))
			},
			"context.percentage.value", "invalid_percentage",
		},
		{
			"percentage NaN",
			func(o *Observation) {
				o.Context.Percentage = observed(math.NaN())
			},
			"context.percentage.value", "nonfinite_value",
		},
		{
			"percentage infinity",
			func(o *Observation) {
				o.Context.Percentage = observed(math.Inf(1))
			},
			"context.percentage.value", "nonfinite_value",
		},
		{
			"invalid consumption scope",
			func(o *Observation) {
				o.Tokens[0].Scope = observed(ConsumptionScope("invalid"))
			},
			"tokens[0].scope.value", "invalid_scope",
		},
		{
			"negative input",
			func(o *Observation) { o.Tokens[0].Input = observed(int64(-1)) },
			"tokens[0].input.value", "negative_value",
		},
		{
			"negative cached input",
			func(o *Observation) {
				o.Tokens[0].CachedInput = observed(int64(-1))
			},
			"tokens[0].cached_input.value", "negative_value",
		},
		{
			"negative uncached input",
			func(o *Observation) {
				o.Tokens[0].UncachedInput = observed(int64(-1))
			},
			"tokens[0].uncached_input.value", "negative_value",
		},
		{
			"negative output",
			func(o *Observation) { o.Tokens[0].Output = observed(int64(-1)) },
			"tokens[0].output.value", "negative_value",
		},
		{
			"negative total",
			func(o *Observation) { o.Tokens[1].Total = observed(int64(-1)) },
			"tokens[1].total.value", "negative_value",
		},
		{
			"invalid quota kind",
			func(o *Observation) {
				o.Quotas[0].Kind = observed(QuotaWindowKind("invalid"))
			},
			"quotas[0].kind.value", "invalid_window_kind",
		},
		{
			"negative quota remaining",
			func(o *Observation) {
				o.Quotas[0].Remaining = observed(float64(-1))
			},
			"quotas[0].remaining.value", "negative_value",
		},
		{
			"quota remaining NaN",
			func(o *Observation) {
				o.Quotas[0].Remaining = observed(math.NaN())
			},
			"quotas[0].remaining.value", "nonfinite_value",
		},
		{
			"quota limit infinity",
			func(o *Observation) {
				o.Quotas[0].Limit = observed(math.Inf(-1))
			},
			"quotas[0].limit.value", "nonfinite_value",
		},
		{
			"negative quota limit",
			func(o *Observation) {
				o.Quotas[0].Limit = observed(float64(-1))
			},
			"quotas[0].limit.value", "negative_value",
		},
		{
			"invalid quota percentage",
			func(o *Observation) {
				o.Quotas[1].RemainingPct = observed(float64(101))
			},
			"quotas[1].remaining_percentage.value", "invalid_percentage",
		},
		{
			"zero quota duration",
			func(o *Observation) {
				o.Quotas[0].DurationSeconds = observed(int64(0))
			},
			"quotas[0].duration_seconds.value", "nonpositive_value",
		},
		{
			"zero quota reset",
			func(o *Observation) {
				o.Quotas[0].ResetsAt = observed(time.Time{})
			},
			"quotas[0].resets_at.value", "invalid_timestamp",
		},
		{
			"negative pending approvals",
			func(o *Observation) {
				o.Execution.PendingApprovals = observed(int64(-1))
			},
			"execution.pending_approvals.value", "negative_value",
		},
		{
			"unavailable boolean contains false",
			func(o *Observation) {
				o.Execution.RateLimited.Provenance = ProvenanceUnavailable
			},
			"execution.rate_limited.value", "unexpected_value",
		},
		{
			"issue missing source",
			func(o *Observation) {
				o.Issues = append(o.Issues, ObservationIssue{
					Code: "test", Message: "test",
				})
			},
			"issues[0].source", "empty_value",
		},
		{
			"issue missing code",
			func(o *Observation) {
				o.Issues = append(o.Issues, ObservationIssue{
					Source: "test", Message: "test",
				})
			},
			"issues[0].code", "empty_value",
		},
		{
			"issue missing message",
			func(o *Observation) {
				o.Issues = append(o.Issues, ObservationIssue{
					Source: "test", Code: "test",
				})
			},
			"issues[0].message", "empty_value",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			o := populatedObservation()
			tc.edit(&o)

			errors := Validate(o)

			if len(errors) != 1 {
				t.Fatalf("got %d errors; want 1: %v", len(errors), errors)
			}

			if errors[0].Field != tc.field ||
				errors[0].Code != tc.code {
				t.Fatalf("unexpected validation error: %+v", errors[0])
			}

			if errors[0].Message == "" || errors[0].Error() == "" {
				t.Fatal("validation error lacks description")
			}
		})
	}
}

func TestValidBoundaryCases(t *testing.T) {
	cases := []struct {
		name string
		edit func(*Observation)
	}{
		{
			"zero values",
			func(o *Observation) {
				o.Context.OccupiedTokens = observed(int64(0))
				o.Context.Percentage = observed(float64(0))
				o.Tokens[0].Input = observed(int64(0))
				o.Quotas[0].Remaining = observed(float64(0))
			},
		},
		{
			"maximum percentage",
			func(o *Observation) {
				o.Context.Percentage = observed(float64(100))
				o.Quotas[0].RemainingPct = observed(float64(100))
			},
		},
		{
			"maximum integer",
			func(o *Observation) {
				o.Tokens[0].Total = observed(int64(math.MaxInt64))
			},
		},
		{
			"derived with basis",
			func(o *Observation) {
				o.Context.Percentage.Provenance = ProvenanceDerived
				o.Context.Percentage.Basis = "synthetic calculation"
			},
		},
		{
			"estimated with basis",
			func(o *Observation) {
				o.Context.Percentage.Provenance = ProvenanceEstimated
				o.Context.Percentage.Basis = "synthetic approximation"
			},
		},
		{
			"explicit unknown scope and window",
			func(o *Observation) {
				o.Tokens[0].Scope = observed(ScopeUnknown)
				o.Quotas[0].Kind = observed(WindowUnknown)
			},
		},
		{
			"UTC equivalent offset",
			func(o *Observation) {
				o.ObservedAt = testTime().In(time.FixedZone("zero", 0))
			},
		},
		{
			"unavailable with collection timestamp",
			func(o *Observation) {
				at := testTime()
				o.Identity.Host = Unavailable[string]("test")
				o.Identity.Host.ObservedAt = &at
			},
		},
		{
			"independent accounting semantics",
			func(o *Observation) {
				o.Tokens[0].Total = observed(int64(7))
				o.Tokens[0].CachedInput = observed(int64(5000))
				o.Context.OccupiedTokens = observed(int64(200000))
				o.Quotas[0].Remaining = observed(float64(200))
				o.Quotas[0].Limit = observed(float64(100))
			},
		},
		{
			"independent measurement timestamps",
			func(o *Observation) {
				at := testTime().Add(-time.Hour)
				o.Context.OccupiedTokens.ObservedAt = &at
			},
		},
		{
			"valid collection issue",
			func(o *Observation) {
				o.Issues = append(o.Issues, ObservationIssue{
					Source:  "test",
					Code:    "not_exposed",
					Message: "measurement not exposed",
				})
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			o := populatedObservation()
			tc.edit(&o)

			if errors := Validate(o); len(errors) != 0 {
				t.Fatalf("valid observation rejected: %v", errors)
			}
		})
	}
}

func TestValidationDeterministicAndNonmutating(t *testing.T) {
	o := populatedObservation()

	o.Identity.Host.Source = ""
	o.Context.Percentage = observed(float64(101))
	o.Tokens[1].Total = observed(int64(-1))

	before, err := json.Marshal(o)
	if err != nil {
		t.Fatal(err)
	}

	first := Validate(o)
	second := Validate(o)

	if !reflect.DeepEqual(first, second) {
		t.Fatal("validation result is nondeterministic")
	}

	want := []string{
		"identity.host.source",
		"context.percentage.value",
		"tokens[1].total.value",
	}

	if len(first) != len(want) {
		t.Fatalf("unexpected error count: %v", first)
	}

	for i, field := range want {
		if first[i].Field != field {
			t.Errorf("error %d field = %s; want %s", i, first[i].Field, field)
		}
	}

	after, err := json.Marshal(o)
	if err != nil {
		t.Fatal(err)
	}

	if string(before) != string(after) {
		t.Fatal("validation modified the observation")
	}
}

func TestValidationReturnsEmptyNonNilErrors(t *testing.T) {
	errors := Validate(NewObservation(testTime()))

	if errors == nil || len(errors) != 0 {
		t.Fatalf("unexpected validation result: %#v", errors)
	}
}

func TestC04TimestampUTCRepresentability(t *testing.T) {
	invalidCases := []struct {
		name  string
		edit  func(*Observation)
		field string
	}{
		{
			"observed_at year 10000 UTC",
			func(o *Observation) {
				o.ObservedAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
			},
			"observed_at",
		},
		{
			"observed_at year -1 UTC",
			func(o *Observation) {
				o.ObservedAt = time.Date(-1, 12, 31, 23, 59, 59, 999999999, time.UTC)
			},
			"observed_at",
		},
		{
			"measurement observed_at year 10000 UTC",
			func(o *Observation) {
				at := time.Date(10000, 1, 1, 0, 30, 0, 0, time.UTC)
				o.Identity.Host.ObservedAt = &at
			},
			"identity.host.observed_at",
		},
		{
			"quota resets_at year -1 UTC",
			func(o *Observation) {
				o.Quotas[0].ResetsAt = observed(time.Date(-1, 12, 31, 23, 30, 0, 0, time.UTC))
			},
			"quotas[0].resets_at.value",
		},
	}

	for _, tc := range invalidCases {
		t.Run("invalid "+tc.name, func(t *testing.T) {
			o := populatedObservation()
			tc.edit(&o)

			errs := Validate(o)
			if len(errs) != 1 || errs[0].Field != tc.field || errs[0].Code != "invalid_timestamp" {
				t.Fatalf("got %+v; want 1 invalid_timestamp error on %s", errs, tc.field)
			}
		})
	}

	validCases := []struct {
		name string
		at   time.Time
	}{
		{"upper UTC neighbor with nanoseconds", time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC)},
		{"lower UTC boundary year 0", time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"lower UTC boundary with nanoseconds", time.Date(0, 1, 1, 0, 0, 0, 123456789, time.UTC)},
	}

	for _, tc := range validCases {
		t.Run("valid "+tc.name, func(t *testing.T) {
			o := populatedObservation()
			o.ObservedAt = tc.at
			if errs := Validate(o); len(errs) != 0 {
				t.Fatalf("valid boundary rejected: %+v", errs)
			}
			if _, err := json.Marshal(o); err != nil {
				t.Fatalf("valid boundary failed JSON marshal: %v", err)
			}
		})
	}
}
