package telemetry

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func testTime() time.Time {
	return time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
}

func observed[T any](value T) Measurement[T] {
	at := testTime()

	return Measurement[T]{
		Value:      &value,
		Provenance: ProvenanceObserved,
		Source:     "synthetic-test-source",
		ObservedAt: &at,
	}
}

func emptyConsumption() TokenConsumption {
	return TokenConsumption{
		Scope:         Unavailable[ConsumptionScope](""),
		ScopeID:       Unavailable[string](""),
		Input:         Unavailable[int64](""),
		CachedInput:   Unavailable[int64](""),
		UncachedInput: Unavailable[int64](""),
		Output:        Unavailable[int64](""),
		Total:         Unavailable[int64](""),
	}
}

func emptyQuota() QuotaWindow {
	return QuotaWindow{
		ID:              Unavailable[string](""),
		Kind:            Unavailable[QuotaWindowKind](""),
		Unit:            Unavailable[string](""),
		Remaining:       Unavailable[float64](""),
		Limit:           Unavailable[float64](""),
		RemainingPct:    Unavailable[float64](""),
		DurationSeconds: Unavailable[int64](""),
		ResetsAt:        Unavailable[time.Time](""),
	}
}

func populatedObservation() Observation {
	o := NewObservation(testTime())

	o.Identity.Host = observed("synthetic-host")
	o.Identity.Provider = observed("synthetic-provider")
	o.Identity.Model = observed("synthetic-model")
	o.Identity.SessionID = observed("synthetic-session")

	o.Reasoning.Requested = observed("high")
	o.Reasoning.Effective = observed("provider-specific-setting")

	o.Context.OccupiedTokens = observed(int64(25000))
	o.Context.CapacityTokens = observed(int64(100000))
	o.Context.Percentage = observed(float64(25))

	request := emptyConsumption()
	request.Scope = observed(ScopeRequest)
	request.ScopeID = observed("request-1")
	request.Input = observed(int64(1000))
	request.CachedInput = observed(int64(800))
	request.UncachedInput = observed(int64(200))
	request.Output = observed(int64(100))
	request.Total = observed(int64(1100))

	session := emptyConsumption()
	session.Scope = observed(ScopeSession)
	session.Total = observed(int64(500000))

	o.Tokens = append(o.Tokens, request, session)

	rolling := emptyQuota()
	rolling.ID = observed("rolling-5h")
	rolling.Kind = observed(WindowRolling)
	rolling.RemainingPct = observed(float64(39))
	rolling.DurationSeconds = observed(int64(18000))
	rolling.ResetsAt = observed(testTime().Add(3 * time.Hour))

	weekly := emptyQuota()
	weekly.ID = observed("weekly")
	weekly.Kind = observed(WindowWeekly)
	weekly.RemainingPct = observed(float64(73))

	o.Quotas = append(o.Quotas, rolling, weekly)

	o.Execution.Activity = observed("reported-active")
	o.Execution.PendingApprovals = observed(int64(0))
	o.Execution.RateLimited = observed(false)
	o.Execution.ToolInterrupted = observed(false)

	return o
}

func TestNewObservation(t *testing.T) {
	local := testTime().In(time.FixedZone("test", -21600))
	o := NewObservation(local)

	if o.ObservedAt.Location() != time.UTC {
		t.Fatal("observation timestamp is not UTC")
	}

	if !o.ObservedAt.Equal(local) {
		t.Fatal("observation timestamp changed its instant")
	}

	if o.Tokens == nil || o.Quotas == nil || o.Issues == nil {
		t.Fatal("collections must be initialized")
	}

	if len(o.Tokens)+len(o.Quotas)+len(o.Issues) != 0 {
		t.Fatal("new observation must not invent records")
	}

	if errors := Validate(o); len(errors) != 0 {
		t.Fatalf("new observation is invalid: %v", errors)
	}
}

func TestUnavailableMeasurement(t *testing.T) {
	m := Unavailable[int64]("synthetic-source")

	if m.Value != nil ||
		m.ObservedAt != nil ||
		m.Provenance != ProvenanceUnavailable ||
		m.Source != "synthetic-source" {
		t.Fatalf("unexpected unavailable measurement: %+v", m)
	}
}

func TestJSONMeasurementSemantics(t *testing.T) {
	cases := []struct {
		name string
		data any
		want string
	}{
		{"unavailable", Unavailable[int64](""), "null"},
		{"zero", observed(int64(0)), "0"},
		{"false", observed(false), "false"},
		{"true", observed(true), "true"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.data)
			if err != nil {
				t.Fatal(err)
			}

			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}

			if got := string(fields["value"]); got != tc.want {
				t.Fatalf("value = %s; want %s", got, tc.want)
			}
		})
	}
}

func TestJSONEmptyCollections(t *testing.T) {
	data, err := json.Marshal(NewObservation(testTime()))
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}

	for _, field := range []string{"tokens", "quotas", "issues"} {
		if got := string(fields[field]); got != "[]" {
			t.Errorf("%s = %s; want []", field, got)
		}
	}
}

func TestObservationJSONRoundTrip(t *testing.T) {
	original := populatedObservation()

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}

	var decoded Observation
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(original, decoded) {
		t.Fatal("JSON round trip changed observation")
	}

	if errors := Validate(decoded); len(errors) != 0 {
		t.Fatalf("decoded observation is invalid: %v", errors)
	}
}

func TestObservationInstancesAreIndependent(t *testing.T) {
	a := NewObservation(testTime())
	b := NewObservation(testTime())

	a.Identity.Host = observed("host-a")
	a.Tokens = append(a.Tokens, emptyConsumption())
	a.Quotas = append(a.Quotas, emptyQuota())

	if b.Identity.Host.Value != nil ||
		len(b.Tokens) != 0 ||
		len(b.Quotas) != 0 {
		t.Fatal("independent observations share state")
	}
}
