package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode"

	"agentfoundry.local/agenttoolkit/internal/platform"
	"agentfoundry.local/agenttoolkit/internal/report"
)

func TestProcessProbeRendering(t *testing.T) {
	observed := time.Date(
		2026, 12, 29, 17, 30, 0, 0, time.UTC,
	)

	started := observed.Add(-90 * time.Second)
	present := true
	absent := false
	parent := 100
	name := "example"
	elapsed := int64(90000)

	complete := platform.ProcessInfo{
		ObservedAt: observed,
		PID:        1234,
		Exists:     &present,
		ParentPID:  &parent,
		Name:       &name,
		StartedAt:  &started,
		ElapsedMS:  &elapsed,
	}

	renderText := func(
		t *testing.T,
		info platform.ProcessInfo,
		collectionErr error,
	) string {
		t.Helper()

		result := buildProcessReport(
			1234, info, collectionErr,
		)

		var out bytes.Buffer

		if err := report.WriteText(
			&out, result, renderProcessPayload,
		); err != nil {
			t.Fatalf("text rendering failed: %v", err)
		}

		return out.String()
	}

	renderJSON := func(
		t *testing.T,
		info platform.ProcessInfo,
		collectionErr error,
	) map[string]json.RawMessage {
		t.Helper()

		result := buildProcessReport(
			1234, info, collectionErr,
		)

		var out bytes.Buffer

		if err := report.WriteJSON(&out, result); err != nil {
			t.Fatalf("JSON rendering failed: %v", err)
		}

		var decoded map[string]json.RawMessage

		if err := json.Unmarshal(
			out.Bytes(), &decoded,
		); err != nil {
			t.Fatalf("invalid JSON: %v", err)
		}

		return decoded
	}

	payload := func(
		t *testing.T,
		envelope map[string]json.RawMessage,
	) map[string]json.RawMessage {
		t.Helper()

		var data map[string]json.RawMessage

		if err := json.Unmarshal(
			envelope["data"], &data,
		); err != nil {
			t.Fatalf("invalid payload: %v", err)
		}

		if len(data) != 6 {
			t.Fatalf("unexpected payload fields: %+v", data)
		}

		return data
	}

	requireJSON := func(
		t *testing.T,
		data map[string]json.RawMessage,
		key, want string,
	) {
		t.Helper()

		if string(data[key]) != want {
			t.Fatalf(
				"%s = %s; want %s",
				key, data[key], want,
			)
		}
	}

	requireText := func(
		t *testing.T,
		output string,
		expected ...string,
	) {
		t.Helper()

		for _, value := range expected {
			if !strings.Contains(output, value) {
				t.Fatalf(
					"missing text %q in %q",
					value, output,
				)
			}
		}
	}

	t.Run("complete_json", func(t *testing.T) {
		envelope := renderJSON(t, complete, nil)

		requireJSON(t, envelope, "schema_version", `"1.0"`)
		requireJSON(t, envelope, "tool", `"process-probe"`)
		requireJSON(t, envelope, "tool_version", `"0.1"`)
		requireJSON(t, envelope, "status", `"ok"`)
		requireJSON(t, envelope, "observed_at",
			`"2026-12-29T17:30:00Z"`)
		requireJSON(t, envelope, "issues", `[]`)

		data := payload(t, envelope)

		requireJSON(t, data, "pid", `1234`)
		requireJSON(t, data, "exists", `true`)
		requireJSON(t, data, "parent_pid", `100`)
		requireJSON(t, data, "name", `"example"`)
		requireJSON(t, data, "started_at",
			`"2026-12-29T17:28:30Z"`)
		requireJSON(t, data, "elapsed_ms", `90000`)
	})

	t.Run("confirmed_absence_json", func(t *testing.T) {
		info := complete
		info.Exists = &absent

		envelope := renderJSON(t, info, nil)
		data := payload(t, envelope)

		requireJSON(t, envelope, "status", `"ok"`)
		requireJSON(t, data, "pid", `1234`)
		requireJSON(t, data, "exists", `false`)

		for _, key := range []string{
			"parent_pid", "name", "started_at", "elapsed_ms",
		} {
			requireJSON(t, data, key, `null`)
		}
	})

	t.Run("unknown_existence_json", func(t *testing.T) {
		info := complete
		info.Exists = nil

		envelope := renderJSON(t, info, nil)
		data := payload(t, envelope)

		requireJSON(t, envelope, "status", `"error"`)
		requireJSON(t, data, "pid", `1234`)

		for _, key := range []string{
			"exists", "parent_pid", "name",
			"started_at", "elapsed_ms",
		} {
			requireJSON(t, data, key, `null`)
		}
	})

	t.Run("partial_json", func(t *testing.T) {
		info := complete
		info.StartedAt = nil
		info.ElapsedMS = nil

		envelope := renderJSON(
			t, info, errors.New("timing unavailable"),
		)

		data := payload(t, envelope)

		requireJSON(t, envelope, "status", `"partial"`)
		requireJSON(t, data, "exists", `true`)
		requireJSON(t, data, "name", `"example"`)
		requireJSON(t, data, "started_at", `null`)
		requireJSON(t, data, "elapsed_ms", `null`)

		var issues []report.Issue

		if err := json.Unmarshal(
			envelope["issues"], &issues,
		); err != nil {
			t.Fatal(err)
		}

		if len(issues) != 3 ||
			issues[0].Field != "started_at" ||
			issues[1].Field != "elapsed_ms" ||
			issues[2].Code != "collection_incomplete" ||
			issues[2].Message != "timing unavailable" {
			t.Fatalf("incorrect issues: %+v", issues)
		}
	})

	t.Run("complete_text", func(t *testing.T) {
		output := renderText(t, complete, nil)

		requireText(t, output,
			"PID:          1234\n",
			"Exists:       true\n",
			"Parent PID:   100\n",
			"Name:         example\n",
			"Started:      2026-12-29T17:28:30Z\n",
			"Elapsed (ms): 90000\n",
		)
	})

	t.Run("confirmed_absence_text", func(t *testing.T) {
		info := complete
		info.Exists = &absent

		output := renderText(t, info, nil)

		requireText(t, output,
			"Exists:       false\n",
			"Parent PID:   unavailable\n",
			"Name:         unavailable\n",
			"Started:      unavailable\n",
			"Elapsed (ms): unavailable\n",
		)
	})

	t.Run("unknown_existence_text", func(t *testing.T) {
		info := complete
		info.Exists = nil

		output := renderText(t, info, nil)

		requireText(t, output,
			"PID:          1234\n",
			"Exists:       unavailable\n",
			"Parent PID:   unavailable\n",
			"Name:         unavailable\n",
			"Started:      unavailable\n",
			"Elapsed (ms): unavailable\n",
		)
	})

	t.Run("zero_values_preserved", func(t *testing.T) {
		info := complete
		zeroParent := 0
		zeroElapsed := int64(0)

		info.ParentPID = &zeroParent
		info.ElapsedMS = &zeroElapsed

		envelope := renderJSON(t, info, nil)
		data := payload(t, envelope)

		requireJSON(t, data, "parent_pid", `0`)
		requireJSON(t, data, "elapsed_ms", `0`)

		output := renderText(t, info, nil)

		requireText(t, output,
			"Parent PID:   0\n",
			"Elapsed (ms): 0\n",
		)
	})

	t.Run("utc_timestamp_normalization", func(t *testing.T) {
		info := complete

		zone := time.FixedZone("offset", -6*3600)
		localObserved := observed.In(zone)
		localStarted := started.In(zone)

		info.ObservedAt = localObserved
		info.StartedAt = &localStarted

		envelope := renderJSON(t, info, nil)
		data := payload(t, envelope)

		requireJSON(t, envelope, "observed_at",
			`"2026-12-29T17:30:00Z"`)
		requireJSON(t, data, "started_at",
			`"2026-12-29T17:28:30Z"`)

		requireText(t, renderText(t, info, nil),
			"Started:      2026-12-29T17:28:30Z\n",
		)
	})

	t.Run("control_character_escaping", func(t *testing.T) {
		raw := "name\x1b[31m\r\n\t\x00\x7f\u0085\u202e\u2028\u2029\\end"

		got := safeProcessText(raw)

		for _, c := range got {
			if unicode.IsControl(c) ||
				unicode.Is(unicode.Cf, c) ||
				c == '\u2028' || c == '\u2029' {
				t.Fatalf("unsafe character retained: %U", c)
			}
		}

		requireText(t, got,
			`\x1b`, `\r`, `\n`, `\t`, `\x00`,
			`\x7f`, `\u0085`, `\u202e`,
			`\u2028`, `\u2029`, `\\end`,
		)
	})

	t.Run("ordinary_unicode_preserved", func(t *testing.T) {
		raw := "process-\u03a9-\u65e5\u672c"

		if got := safeProcessText(raw); got != raw {
			t.Fatalf("ordinary Unicode changed: %q", got)
		}
	})

	t.Run("process_name_text_safety", func(t *testing.T) {
		info := complete
		unsafeName := "example\x1b[31m\nStatus: forged"

		info.Name = &unsafeName

		output := renderText(t, info, nil)

		if strings.ContainsRune(output, '\x1b') ||
			strings.Contains(output, "\nStatus: forged") {
			t.Fatal("process name injected terminal output")
		}

		requireText(t, output,
			`Name:         example\x1b[31m\nStatus: forged`,
		)
	})

	t.Run("process_name_json_roundtrip", func(t *testing.T) {
		info := complete
		raw := "example\x1b[31m\n\u202e\\end"

		info.Name = &raw

		envelope := renderJSON(t, info, nil)
		data := payload(t, envelope)

		var decoded string

		if err := json.Unmarshal(
			data["name"], &decoded,
		); err != nil {
			t.Fatal(err)
		}

		if decoded != raw {
			t.Fatal("JSON changed the original process name")
		}
	})
}
