package platform

import "time"

// ProcessInfo represents a read-only observation of a
// process at a specific point in time.
//
// Nil fields represent unavailable observations.
// Process existence must not be inferred from an
// access-denied or otherwise unsuccessful query.
type ProcessInfo struct {
	ObservedAt time.Time  `json:"observed_at"`
	PID        int        `json:"pid"`
	Exists     *bool      `json:"exists"`
	ParentPID  *int       `json:"parent_pid"`
	Name       *string    `json:"name"`
	StartedAt  *time.Time `json:"started_at"`
	ElapsedMS  *int64     `json:"elapsed_ms"`
}

// ProcessCollector defines the platform-independent
// contract for read-only process observation.
type ProcessCollector interface {
	CollectProcess(pid int) (ProcessInfo, error)
}
