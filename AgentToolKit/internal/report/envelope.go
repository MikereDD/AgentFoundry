package report

import "time"

const SchemaVersion = "1.0"

type Status string

const (
	StatusOK      Status = "ok"
	StatusPartial Status = "partial"
	StatusError   Status = "error"
)

type Issue struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

type Envelope[T any] struct {
	SchemaVersion string    `json:"schema_version"`
	Tool          string    `json:"tool"`
	ToolVersion   string    `json:"tool_version"`
	ObservedAt    time.Time `json:"observed_at"`
	Status        Status    `json:"status"`
	Data          *T        `json:"data"`
	Issues        []Issue   `json:"issues"`
}

func New[T any](
	tool string,
	version string,
	observedAt time.Time,
	data T,
) Envelope[T] {
	return Envelope[T]{
		SchemaVersion: SchemaVersion,
		Tool:          tool,
		ToolVersion:   version,
		ObservedAt:    observedAt.UTC(),
		Status:        StatusOK,
		Data:          &data,
		Issues:        []Issue{},
	}
}
