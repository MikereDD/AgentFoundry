package report

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNewEnvelope(t *testing.T) {
	type payload struct {
		Hostname string `json:"hostname"`
	}

	observed := time.Date(
		2026, 12, 28, 12, 0, 0, 0,
		time.FixedZone("test", -6*3600),
	)

	result := New(
		"system-probe",
		"0.1",
		observed,
		payload{Hostname: "test-host"},
	)

	t.Run("schema version", func(t *testing.T) {
		if result.SchemaVersion != "1.0" {
			t.Fatal("incorrect schema version")
		}
	})

	t.Run("tool identity", func(t *testing.T) {
		if result.Tool != "system-probe" ||
			result.ToolVersion != "0.1" {
			t.Fatal("incorrect tool identity")
		}
	})

	t.Run("status", func(t *testing.T) {
		if result.Status != StatusOK {
			t.Fatal("expected ok status")
		}
	})

	t.Run("payload", func(t *testing.T) {
		if result.Data == nil ||
			result.Data.Hostname != "test-host" {
			t.Fatal("incorrect payload")
		}
	})

	t.Run("timestamp", func(t *testing.T) {
		if !result.ObservedAt.Equal(observed) ||
			result.ObservedAt.Location() != time.UTC {
			t.Fatal("incorrect UTC timestamp")
		}
	})

	t.Run("issues", func(t *testing.T) {
		if result.Issues == nil || len(result.Issues) != 0 {
			t.Fatal("expected initialized empty issues")
		}
	})

	t.Run("JSON contract", func(t *testing.T) {
		encoded, err := json.Marshal(result)
		if err != nil {
			t.Fatal(err)
		}

		expected := `{"schema_version":"1.0","tool":"system-probe","tool_version":"0.1","observed_at":"2026-12-28T18:00:00Z","status":"ok","data":{"hostname":"test-host"},"issues":[]}`

		if string(encoded) != expected {
			t.Errorf("JSON = %s; want %s", encoded, expected)
		}
	})
}
