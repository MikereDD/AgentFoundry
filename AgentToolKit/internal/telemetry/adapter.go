package telemetry

import (
	"context"
	"strings"
)

// CapabilityState describes implemented collection support,
// not availability during an individual invocation.
type CapabilityState string

const (
	CapabilitySupported   CapabilityState = "supported"
	CapabilityUnsupported CapabilityState = "unsupported"
	CapabilityUnknown     CapabilityState = "unknown"
)

// Capabilities declares support for portable telemetry categories.
type Capabilities struct {
	Identity    CapabilityState `json:"identity"`
	Reasoning   CapabilityState `json:"reasoning"`
	Context     CapabilityState `json:"context"`
	Consumption CapabilityState `json:"consumption"`
	Quota       CapabilityState `json:"quota"`
	Execution   CapabilityState `json:"execution"`
}

// UnknownCapabilities makes no unsupported assumptions about
// an adapter's collection implementation.
func UnknownCapabilities() Capabilities {
	return Capabilities{
		Identity:    CapabilityUnknown,
		Reasoning:   CapabilityUnknown,
		Context:     CapabilityUnknown,
		Consumption: CapabilityUnknown,
		Quota:       CapabilityUnknown,
		Execution:   CapabilityUnknown,
	}
}

// AdapterDescriptor identifies an implementation independently
// of the host and model identities reported by its observations.
type AdapterDescriptor struct {
	ID           string       `json:"id"`
	Version      string       `json:"version"`
	Capabilities Capabilities `json:"capabilities"`
}

// CollectionRequest identifies an explicitly selected adapter
// and collection target. Target interpretation belongs to
// the selected adapter.
type CollectionRequest struct {
	AdapterID string `json:"adapter_id"`
	Target    string `json:"target"`
}

// Adapter defines read-only telemetry collection.
//
// Implementations must honor cancellation where supported,
// preserve measurement provenance, and report unavailable
// information without inventing values.
//
// A nil error does not imply complete telemetry availability.
// A non-nil error indicates collection-level failure.
//
// Implementations must not collect credentials, modify source
// state, or perform automatic provider switching.
type Adapter interface {
	Descriptor() AdapterDescriptor

	Collect(
		ctx context.Context,
		request CollectionRequest,
	) (Observation, error)
}

func validateCapability(
	v *validator,
	field string,
	state CapabilityState,
) {
	switch state {
	case CapabilitySupported, CapabilityUnsupported, CapabilityUnknown:
	default:
		v.add(field, "invalid_capability",
			"unrecognized capability state")
	}
}

// ValidateDescriptor checks adapter metadata without collecting data.
func ValidateDescriptor(d AdapterDescriptor) []ValidationError {
	v := validator{errors: []ValidationError{}}

	validateString(&v, "id", d.ID)
	validateString(&v, "version", d.Version)

	validateCapability(&v, "capabilities.identity",
		d.Capabilities.Identity)

	validateCapability(&v, "capabilities.reasoning",
		d.Capabilities.Reasoning)

	validateCapability(&v, "capabilities.context",
		d.Capabilities.Context)

	validateCapability(&v, "capabilities.consumption",
		d.Capabilities.Consumption)

	validateCapability(&v, "capabilities.quota",
		d.Capabilities.Quota)

	validateCapability(&v, "capabilities.execution",
		d.Capabilities.Execution)

	return v.errors
}

// ValidateRequest checks explicit adapter selection and target
// presence without interpreting or accessing the target.
func ValidateRequest(
	request CollectionRequest,
	descriptor AdapterDescriptor,
) []ValidationError {
	v := validator{errors: []ValidationError{}}

	validateString(&v, "adapter_id", request.AdapterID)
	validateString(&v, "target", request.Target)

	if strings.TrimSpace(request.AdapterID) != "" &&
		request.AdapterID != descriptor.ID {
		v.add("adapter_id", "adapter_mismatch",
			"requested adapter does not match selected adapter")
	}

	if strings.ContainsRune(request.Target, '\x00') {
		v.add("target", "invalid_target",
			"collection target must not contain NUL")
	}

	return v.errors
}
