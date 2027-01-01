package session

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNewObservation(t *testing.T) {
	stamp := time.Date(
		2026, 12, 29, 12, 0, 0, 0,
		time.FixedZone("CST", -6*60*60),
	)

	t.Run("requested identity retained", func(t *testing.T) {
		got := NewObservation(1234, stamp)

		if got.RequestedPID != 1234 {
			t.Fatalf("unexpected PID: %d", got.RequestedPID)
		}
	})

	t.Run("timestamp normalized to UTC", func(t *testing.T) {
		got := NewObservation(1234, stamp)

		if !got.ObservedAt.Equal(stamp) ||
			got.ObservedAt.Location() != time.UTC {
			t.Fatalf("unexpected timestamp: %v", got.ObservedAt)
		}
	})

	t.Run("unavailable sources remain nil", func(t *testing.T) {
		got := NewObservation(1234, stamp)

		if got.System != nil || got.Process != nil {
			t.Fatal("unobserved sources must remain unavailable")
		}
	})

	t.Run("empty collections initialized", func(t *testing.T) {
		got := NewObservation(1234, stamp)

		if got.Activity == nil || len(got.Activity) != 0 {
			t.Fatal("expected initialized empty activity")
		}

		if got.Issues == nil || len(got.Issues) != 0 {
			t.Fatal("expected initialized empty issues")
		}
	})

	t.Run("JSON unavailable and empty semantics", func(t *testing.T) {
		got := NewObservation(1234, stamp)

		raw, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}

		var fields map[string]json.RawMessage

		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}

		expected := map[string]string{
			"requested_pid": "1234",
			"system":        "null",
			"process":       "null",
			"activity":      "[]",
			"issues":        "[]",
		}

		for key, want := range expected {
			if string(fields[key]) != want {
				t.Errorf("%s: got %s, want %s",
					key, fields[key], want)
			}
		}
	})
}

func TestActivityObservation(t *testing.T) {
	t.Run("unavailable metadata remains null", func(t *testing.T) {
		got := ActivityObservation{
			Path:       "reviewer.log",
			Provenance: ProvenanceUnavailable,
		}

		raw, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}

		var fields map[string]json.RawMessage

		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}

		for _, key := range []string{
			"observed_at",
			"exists",
			"size_bytes",
			"modified_at",
		} {
			if string(fields[key]) != "null" {
				t.Errorf("%s must be null", key)
			}
		}
	})

	t.Run("zero size differs from unavailable size", func(t *testing.T) {
		zero := int64(0)
		exists := true

		got := ActivityObservation{
			Path:       "reviewer.log",
			Provenance: ProvenanceObserved,
			Exists:     &exists,
			SizeBytes:  &zero,
		}

		raw, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}

		var fields map[string]json.RawMessage

		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}

		if string(fields["size_bytes"]) != "0" {
			t.Fatal("observed zero size must remain zero")
		}

		if string(fields["exists"]) != "true" {
			t.Fatal("observed presence must remain true")
		}
	})
}

func TestProvenanceValues(t *testing.T) {
	expected := map[Provenance]string{
		ProvenanceObserved:    "observed",
		ProvenanceDerived:     "derived",
		ProvenanceUnavailable: "unavailable",
	}

	for value, want := range expected {
		if string(value) != want {
			t.Errorf("got %q, want %q", value, want)
		}
	}
}
