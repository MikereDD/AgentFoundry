package platform

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestProcessInfoContract(t *testing.T) {
	observed := time.Date(
		2026, 12, 28, 18, 0, 0, 0, time.UTC,
	)

	t.Run("unknown_observations", func(t *testing.T) {
		info := ProcessInfo{
			ObservedAt: observed,
			PID:        12345,
		}

		data, err := json.Marshal(info)
		if err != nil {
			t.Fatal(err)
		}

		expected := []string{
			`"pid":12345`,
			`"exists":null`,
			`"parent_pid":null`,
			`"name":null`,
			`"started_at":null`,
			`"elapsed_ms":null`,
		}

		for _, field := range expected {
			if !strings.Contains(string(data), field) {
				t.Errorf("missing expected field %s", field)
			}
		}
	})

	t.Run("confirmed_nonexistent", func(t *testing.T) {
		exists := false

		info := ProcessInfo{
			ObservedAt: observed,
			PID:        12345,
			Exists:     &exists,
		}

		data, err := json.Marshal(info)
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(data), `"exists":false`) {
			t.Error("confirmed absence must not be null")
		}
	})

	t.Run("confirmed_existing", func(t *testing.T) {
		exists := true

		info := ProcessInfo{
			ObservedAt: observed,
			PID:        12345,
			Exists:     &exists,
		}

		data, err := json.Marshal(info)
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(data), `"exists":true`) {
			t.Error("confirmed existence must be true")
		}
	})

	t.Run("legitimate_zero_values", func(t *testing.T) {
		parent := 0
		elapsed := int64(0)

		info := ProcessInfo{
			ObservedAt: observed,
			PID:        12345,
			ParentPID:  &parent,
			ElapsedMS:  &elapsed,
		}

		data, err := json.Marshal(info)
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(data), `"parent_pid":0`) {
			t.Error("zero parent PID must not be null")
		}

		if !strings.Contains(string(data), `"elapsed_ms":0`) {
			t.Error("zero elapsed time must not be null")
		}
	})

	t.Run("process_identity", func(t *testing.T) {
		started := observed.Add(-time.Minute)
		exists := true
		name := "test-process"
		parent := 100
		elapsed := int64(60000)

		info := ProcessInfo{
			ObservedAt: observed,
			PID:        12345,
			Exists:     &exists,
			ParentPID:  &parent,
			Name:       &name,
			StartedAt:  &started,
			ElapsedMS:  &elapsed,
		}

		data, err := json.Marshal(info)
		if err != nil {
			t.Fatal(err)
		}

		var decoded ProcessInfo

		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatal(err)
		}

		if decoded.PID != info.PID {
			t.Error("PID changed during JSON round trip")
		}

		if decoded.StartedAt == nil ||
			!decoded.StartedAt.Equal(started) {
			t.Error("process start time changed")
		}

		if decoded.ElapsedMS == nil ||
			*decoded.ElapsedMS != elapsed {
			t.Error("elapsed time changed")
		}

		if decoded.Name == nil || *decoded.Name != name {
			t.Error("process name changed")
		}

		if decoded.ParentPID == nil ||
			*decoded.ParentPID != parent {
			t.Error("parent PID changed")
		}

		if decoded.Exists == nil || !*decoded.Exists {
			t.Error("process existence changed")
		}

		if !decoded.ObservedAt.Equal(observed) {
			t.Error("observation timestamp changed")
		}
	})
}
