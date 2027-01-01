package telemetry

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func testDescriptor() AdapterDescriptor {
	return AdapterDescriptor{
		ID:      "synthetic-adapter",
		Version: "0.1",
		Capabilities: Capabilities{
			Identity:    CapabilitySupported,
			Reasoning:   CapabilityUnknown,
			Context:     CapabilitySupported,
			Consumption: CapabilitySupported,
			Quota:       CapabilityUnsupported,
			Execution:   CapabilityUnknown,
		},
	}
}

func TestUnknownCapabilities(t *testing.T) {
	c := UnknownCapabilities()

	states := []CapabilityState{
		c.Identity,
		c.Reasoning,
		c.Context,
		c.Consumption,
		c.Quota,
		c.Execution,
	}

	for i, state := range states {
		if state != CapabilityUnknown {
			t.Errorf("capability %d = %q; want unknown", i, state)
		}
	}

	d := testDescriptor()
	d.Capabilities = c

	if errs := ValidateDescriptor(d); len(errs) != 0 {
		t.Fatalf("unknown capabilities rejected: %v", errs)
	}
}

func TestValidAdapterDescriptor(t *testing.T) {
	errs := ValidateDescriptor(testDescriptor())

	if errs == nil || len(errs) != 0 {
		t.Fatalf("unexpected validation result: %#v", errs)
	}
}

func TestDescriptorValidation(t *testing.T) {
	cases := []struct {
		name  string
		edit  func(*AdapterDescriptor)
		field string
		code  string
	}{
		{
			"missing ID",
			func(d *AdapterDescriptor) { d.ID = "" },
			"id", "empty_value",
		},
		{
			"missing version",
			func(d *AdapterDescriptor) { d.Version = " " },
			"version", "empty_value",
		},
		{
			"invalid identity capability",
			func(d *AdapterDescriptor) {
				d.Capabilities.Identity = "invalid"
			},
			"capabilities.identity", "invalid_capability",
		},
		{
			"invalid reasoning capability",
			func(d *AdapterDescriptor) {
				d.Capabilities.Reasoning = ""
			},
			"capabilities.reasoning", "invalid_capability",
		},
		{
			"invalid context capability",
			func(d *AdapterDescriptor) {
				d.Capabilities.Context = "invalid"
			},
			"capabilities.context", "invalid_capability",
		},
		{
			"invalid consumption capability",
			func(d *AdapterDescriptor) {
				d.Capabilities.Consumption = "invalid"
			},
			"capabilities.consumption", "invalid_capability",
		},
		{
			"invalid quota capability",
			func(d *AdapterDescriptor) {
				d.Capabilities.Quota = "invalid"
			},
			"capabilities.quota", "invalid_capability",
		},
		{
			"invalid execution capability",
			func(d *AdapterDescriptor) {
				d.Capabilities.Execution = "invalid"
			},
			"capabilities.execution", "invalid_capability",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := testDescriptor()
			tc.edit(&d)

			errs := ValidateDescriptor(d)

			if len(errs) != 1 {
				t.Fatalf("expected one error: %v", errs)
			}

			if errs[0].Field != tc.field ||
				errs[0].Code != tc.code {
				t.Fatalf("unexpected error: %+v", errs[0])
			}
		})
	}
}

func TestDescriptorJSONRoundTrip(t *testing.T) {
	original := testDescriptor()

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}

	var decoded AdapterDescriptor

	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(original, decoded) {
		t.Fatal("descriptor changed during JSON round trip")
	}
}

func TestDescriptorValidationDeterministic(t *testing.T) {
	d := AdapterDescriptor{}

	first := ValidateDescriptor(d)
	second := ValidateDescriptor(d)

	if len(first) != 8 {
		t.Fatalf("expected eight errors: %v", first)
	}

	if !reflect.DeepEqual(first, second) {
		t.Fatal("descriptor validation is nondeterministic")
	}
}

func TestCollectionRequestValidation(t *testing.T) {
	d := testDescriptor()

	cases := []struct {
		name    string
		request CollectionRequest
		field   string
		code    string
	}{
		{
			"valid",
			CollectionRequest{d.ID, "synthetic-target"},
			"", "",
		},
		{
			"target with spaces",
			CollectionRequest{d.ID, "synthetic target"},
			"", "",
		},
		{
			"missing adapter",
			CollectionRequest{"", "synthetic-target"},
			"adapter_id", "empty_value",
		},
		{
			"missing target",
			CollectionRequest{d.ID, " "},
			"target", "empty_value",
		},
		{
			"wrong adapter",
			CollectionRequest{"different-adapter", "target"},
			"adapter_id", "adapter_mismatch",
		},
		{
			"case-sensitive selection",
			CollectionRequest{"Synthetic-Adapter", "target"},
			"adapter_id", "adapter_mismatch",
		},
		{
			"target contains NUL",
			CollectionRequest{d.ID, "target\x00suffix"},
			"target", "invalid_target",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := ValidateRequest(tc.request, d)

			if tc.code == "" {
				if errs == nil || len(errs) != 0 {
					t.Fatalf("valid request rejected: %v", errs)
				}
				return
			}

			if len(errs) != 1 {
				t.Fatalf("expected one error: %v", errs)
			}

			if errs[0].Field != tc.field ||
				errs[0].Code != tc.code {
				t.Fatalf("unexpected error: %+v", errs[0])
			}
		})
	}
}

// syntheticAdapter verifies interface compatibility without
// accessing a provider, filesystem, or network.
type syntheticAdapter struct{}

var _ Adapter = syntheticAdapter{}

func (syntheticAdapter) Descriptor() AdapterDescriptor {
	return testDescriptor()
}

func (a syntheticAdapter) Collect(
	ctx context.Context,
	request CollectionRequest,
) (Observation, error) {
	if err := ctx.Err(); err != nil {
		return Observation{}, err
	}

	if errs := ValidateRequest(request, a.Descriptor()); len(errs) != 0 {
		return Observation{}, errs[0]
	}

	return NewObservation(testTime()), nil
}

func TestAdapterInterface(t *testing.T) {
	var a Adapter = syntheticAdapter{}

	request := CollectionRequest{
		AdapterID: a.Descriptor().ID,
		Target:    "synthetic-target",
	}

	o, err := a.Collect(context.Background(), request)

	if err != nil {
		t.Fatal(err)
	}

	if errs := Validate(o); len(errs) != 0 {
		t.Fatalf("invalid observation: %v", errs)
	}

	// Implemented support does not guarantee availability.
	if a.Descriptor().Capabilities.Identity != CapabilitySupported ||
		o.Identity.Host.Provenance != ProvenanceUnavailable ||
		o.Identity.Host.Value != nil {
		t.Fatal("capability support confused with availability")
	}

	// Unsupported quota collection must not invent records.
	if len(o.Quotas) != 0 {
		t.Fatal("synthetic adapter invented quota records")
	}
}

func TestAdapterCancellation(t *testing.T) {
	var a Adapter = syntheticAdapter{}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := a.Collect(ctx, CollectionRequest{
		AdapterID: a.Descriptor().ID,
		Target:    "synthetic-target",
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation; got %v", err)
	}
}

func TestAdapterRejectsWrongSelection(t *testing.T) {
	var a Adapter = syntheticAdapter{}

	_, err := a.Collect(context.Background(), CollectionRequest{
		AdapterID: "different-adapter",
		Target:    "synthetic-target",
	})

	var validationErr ValidationError

	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error; got %v", err)
	}

	if validationErr.Code != "adapter_mismatch" {
		t.Fatalf("unexpected error: %v", err)
	}
}
