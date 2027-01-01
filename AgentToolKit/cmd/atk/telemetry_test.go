package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/report"
	"agentfoundry.local/agenttoolkit/internal/telemetry"
	"agentfoundry.local/agenttoolkit/internal/telemetry/codex"
)

type telemetryTestAdapter struct {
	descriptor  telemetry.AdapterDescriptor
	observation telemetry.Observation
	err         error
	calls       int
	request     telemetry.CollectionRequest
}

func (a *telemetryTestAdapter) Descriptor() telemetry.AdapterDescriptor {
	return a.descriptor
}

func (a *telemetryTestAdapter) Collect(
	ctx context.Context,
	request telemetry.CollectionRequest,
) (telemetry.Observation, error) {
	a.calls++
	a.request = request
	return a.observation, a.err
}

func telemetryTestTime() time.Time {
	return time.Date(2026, 12, 29, 20, 0, 0, 0, time.UTC)
}

func newTelemetryTestAdapter() *telemetryTestAdapter {
	at := telemetryTestTime().Add(-24 * time.Hour)
	o := telemetry.NewObservation(at)
	capacity := int64(475000)

	o.Context.CapacityTokens = telemetry.Measurement[int64]{
		Value:      &capacity,
		Provenance: telemetry.ProvenanceObserved,
		Source:     "synthetic.capacity",
		ObservedAt: &at,
	}

	return &telemetryTestAdapter{
		descriptor:  (codex.Adapter{}).Descriptor(),
		observation: o,
	}
}

func telemetryTestArgs() []string {
	return []string{
		"--adapter", codex.AdapterID,
		"--source", "rollout-synthetic.jsonl",
		"--json",
	}
}

func TestTelemetryCLIInvalidArguments(t *testing.T) {
	cases := [][]string{
		{},
		{"--adapter"},
		{"--source"},
		{"--json"},
		{"--unknown"},
		{"--adapter", "unknown", "--source", "test.jsonl"},
		{"--adapter", codex.AdapterID},
		{"--source", "test.jsonl"},
		{"--adapter", codex.AdapterID, "--source", ""},
		{"--adapter", codex.AdapterID, "--source", " "},
		{"--adapter", codex.AdapterID, "--source", "--json"},
		{"--adapter", codex.AdapterID, "--source", "bad\x00path"},
		append(telemetryTestArgs(), "--json"),
		append(telemetryTestArgs(), "--help"),
		append(telemetryTestArgs(), "--source", "duplicate.jsonl"),
		append(telemetryTestArgs(), "--adapter", codex.AdapterID),
	}

	for _, args := range cases {
		a := newTelemetryTestAdapter()
		var out, stderr bytes.Buffer

		code := runTelemetryWithDependencies(
			args, &out, &stderr, a, telemetryTestTime,
		)

		if code != 2 || a.calls != 0 ||
			out.Len() != 0 || stderr.Len() == 0 {
			t.Errorf("invalid arguments accepted: %q", args)
		}
	}
}

func TestTelemetryCLIHelp(t *testing.T) {
	for _, flag := range []string{"--help", "-h"} {
		var out, stderr bytes.Buffer

		code := runTelemetryWithDependencies(
			[]string{flag}, &out, &stderr, nil, nil,
		)

		if code != 0 || stderr.Len() != 0 ||
			!strings.Contains(out.String(), "Usage: atk telemetry") {
			t.Fatalf("help failed: %s", flag)
		}
	}
}

func TestTelemetryCLIDispatch(t *testing.T) {
	var out, stderr bytes.Buffer

	code := run(
		[]string{"telemetry", "--help"}, &out, &stderr,
	)

	if code != 0 ||
		!strings.Contains(out.String(), "Usage: atk telemetry") {
		t.Fatal("telemetry dispatcher failed")
	}

	out.Reset()
	stderr.Reset()

	if run([]string{"help"}, &out, &stderr) != 0 ||
		!strings.Contains(out.String(), "telemetry") {
		t.Fatal("telemetry missing from public help")
	}
}

func TestTelemetryCLIJSON(t *testing.T) {
	a := newTelemetryTestAdapter()
	var out, stderr bytes.Buffer

	code := runTelemetryWithDependencies(
		telemetryTestArgs(), &out, &stderr,
		a, telemetryTestTime,
	)

	if code != 0 || a.calls != 1 || stderr.Len() != 0 {
		t.Fatal("successful collection failed")
	}

	if a.request.AdapterID != codex.AdapterID ||
		a.request.Target != "rollout-synthetic.jsonl" {
		t.Fatal("collection request changed")
	}

	var result report.Envelope[telemetryPayload]

	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	if result.Status != report.StatusOK ||
		result.SchemaVersion != report.SchemaVersion ||
		result.Tool != "telemetry" ||
		result.ToolVersion != version ||
		result.Data == nil ||
		result.Data.Observation == nil {
		t.Fatal("invalid report envelope")
	}

	if result.Data.Adapter != a.descriptor {
		t.Fatal("adapter descriptor changed")
	}

	o := result.Data.Observation

	if !result.ObservedAt.Equal(telemetryTestTime()) ||
		!o.ObservedAt.Equal(a.observation.ObservedAt) {
		t.Fatal("report and historical timestamps conflated")
	}

	if o.Context.CapacityTokens.Value == nil ||
		*o.Context.CapacityTokens.Value != 475000 ||
		o.Context.CapacityTokens.Provenance != telemetry.ProvenanceObserved {
		t.Fatal("observed measurement changed")
	}

	if o.Context.OccupiedTokens.Value != nil ||
		o.Context.OccupiedTokens.Provenance != telemetry.ProvenanceUnavailable {
		t.Fatal("unavailable measurement changed")
	}

	if strings.Contains(out.String(), a.request.Target) {
		t.Fatal("source path leaked")
	}
}

func TestTelemetryCLIText(t *testing.T) {
	a := newTelemetryTestAdapter()
	var out, stderr bytes.Buffer

	args := telemetryTestArgs()
	args = args[:len(args)-1]

	code := runTelemetryWithDependencies(
		args, &out, &stderr, a, telemetryTestTime,
	)

	if code != 0 || stderr.Len() != 0 {
		t.Fatal("text report failed")
	}

	for _, expected := range []string{
		"Historical observation:",
		"475000 [observed]",
		"unavailable [unavailable]",
		"synthetic.capacity",
		"Historical telemetry is not current account allowance.",
	} {
		if !strings.Contains(out.String(), expected) {
			t.Errorf("missing text: %s", expected)
		}
	}
}

func TestTelemetryCLICollectionFailure(t *testing.T) {
	a := newTelemetryTestAdapter()
	a.err = errors.New("PRIVATE_PATH_SENTINEL")

	var out, stderr bytes.Buffer

	code := runTelemetryWithDependencies(
		telemetryTestArgs(), &out, &stderr,
		a, telemetryTestTime,
	)

	var result report.Envelope[telemetryPayload]

	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	if code != 1 ||
		result.Status != report.StatusError ||
		result.Data == nil ||
		result.Data.Observation != nil ||
		len(result.Issues) != 1 {
		t.Fatal("collection failure misclassified")
	}

	if strings.Contains(
		out.String()+stderr.String(), "PRIVATE_PATH_SENTINEL",
	) {
		t.Fatal("private error content leaked")
	}
}

func TestTelemetryCLIInvalidObservation(t *testing.T) {
	a := newTelemetryTestAdapter()
	a.observation = telemetry.Observation{}

	var out, stderr bytes.Buffer

	code := runTelemetryWithDependencies(
		telemetryTestArgs(), &out, &stderr,
		a, telemetryTestTime,
	)

	var result report.Envelope[telemetryPayload]

	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	if code != 1 ||
		result.Status != report.StatusError ||
		result.Data == nil ||
		result.Data.Observation != nil ||
		len(result.Issues) != 1 ||
		result.Issues[0].Code != "invalid_observation" {
		t.Fatal("invalid observation accepted")
	}
}

func TestTelemetryCLIPartialObservation(t *testing.T) {
	a := newTelemetryTestAdapter()

	a.observation.Issues = append(
		a.observation.Issues,
		telemetry.ObservationIssue{
			Source:  "synthetic",
			Code:    "incomplete",
			Message: "Synthetic source issue.",
		},
	)

	var out, stderr bytes.Buffer

	code := runTelemetryWithDependencies(
		telemetryTestArgs(), &out, &stderr,
		a, telemetryTestTime,
	)

	var result report.Envelope[telemetryPayload]

	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	if code != 1 ||
		result.Status != report.StatusPartial ||
		result.Data == nil ||
		result.Data.Observation == nil ||
		len(result.Issues) == 0 {
		t.Fatal("partial observation misclassified")
	}
}

type telemetryFailWriter struct{}

func (telemetryFailWriter) Write([]byte) (int, error) {
	return 0, errors.New("PRIVATE_WRITER_SENTINEL")
}

func TestTelemetryCLIOutputFailure(t *testing.T) {
	for _, args := range [][]string{
		{"--help"},
		telemetryTestArgs(),
		{"--adapter", codex.AdapterID, "--source", "test.jsonl"},
	} {
		var stderr bytes.Buffer

		code := runTelemetryWithDependencies(
			args, telemetryFailWriter{}, &stderr,
			newTelemetryTestAdapter(), telemetryTestTime,
		)

		if code != 1 ||
			!strings.Contains(stderr.String(), "output failed") ||
			strings.Contains(stderr.String(), "PRIVATE_WRITER_SENTINEL") {
			t.Fatal("output failure mishandled")
		}
	}
}

func TestTelemetryCLIDependencyFailure(t *testing.T) {
	var out, stderr bytes.Buffer

	if runTelemetryWithDependencies(
		telemetryTestArgs(), &out, &stderr,
		nil, telemetryTestTime,
	) != 1 {
		t.Fatal("missing adapter accepted")
	}

	if runTelemetryWithDependencies(
		telemetryTestArgs(), &out, &stderr,
		newTelemetryTestAdapter(), nil,
	) != 1 {
		t.Fatal("missing clock accepted")
	}

	a := newTelemetryTestAdapter()
	a.descriptor.ID = "wrong-adapter"

	if runTelemetryWithDependencies(
		telemetryTestArgs(), &out, &stderr,
		a, telemetryTestTime,
	) != 1 || a.calls != 0 {
		t.Fatal("mismatched adapter accepted")
	}
}

func TestC04TelemetryCLITimestampRepresentability(t *testing.T) {
	writeRollout := func(t *testing.T, ts string) string {
		t.Helper()
		dir := t.TempDir()
		p := filepath.Join(dir, "rollout.jsonl")
		line := `{"timestamp":"` + ts + `","type":"event_msg","payload":{"type":"token_count","info":{"model_context_window":100000}}}` + "\n"
		if err := os.WriteFile(p, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}

	for _, ts := range []string{
		"9999-12-31T23:30:00-01:00",
		"0000-01-01T00:30:00+01:00",
	} {
		t.Run("reject crossing "+ts, func(t *testing.T) {
			path := writeRollout(t, ts)

			var textOut, textErr bytes.Buffer
			textCode := runTelemetryWithDependencies(
				[]string{"--adapter", codex.AdapterID, "--source", path},
				&textOut, &textErr, codex.Adapter{}, telemetryTestTime,
			)
			if textCode != 1 || textErr.Len() != 0 ||
				!strings.Contains(textOut.String(), "Status:     error") ||
				!strings.Contains(textOut.String(), "[collection_failed] Invalid telemetry data.") {
				t.Fatalf("text mode: code=%d stderr=%q stdout=%q", textCode, textErr.String(), textOut.String())
			}

			var jsonOut, jsonErr bytes.Buffer
			jsonCode := runTelemetryWithDependencies(
				[]string{"--adapter", codex.AdapterID, "--source", path, "--json"},
				&jsonOut, &jsonErr, codex.Adapter{}, telemetryTestTime,
			)
			if jsonCode != 1 || jsonErr.Len() != 0 {
				t.Fatalf("json mode: code=%d stderr=%q stdout=%q", jsonCode, jsonErr.String(), jsonOut.String())
			}
			var result report.Envelope[telemetryPayload]
			if err := json.Unmarshal(jsonOut.Bytes(), &result); err != nil {
				t.Fatalf("invalid JSON envelope: %v\n%s", err, jsonOut.String())
			}
			if result.Status != report.StatusError || len(result.Issues) == 0 ||
				result.Issues[0].Code != "collection_failed" ||
				result.Issues[0].Message != "Invalid telemetry data." {
				t.Fatalf("unexpected JSON error report: %+v", result)
			}
		})
	}

	t.Run("accept valid upper neighbor in text and JSON", func(t *testing.T) {
		path := writeRollout(t, "9999-12-31T22:59:59.123456789-01:00")
		wantTS := "9999-12-31T23:59:59.123456789Z"

		var textOut, textErr bytes.Buffer
		textCode := runTelemetryWithDependencies(
			[]string{"--adapter", codex.AdapterID, "--source", path},
			&textOut, &textErr, codex.Adapter{}, telemetryTestTime,
		)
		if textCode != 0 || textErr.Len() != 0 ||
			!strings.Contains(textOut.String(), "Status:     ok") ||
			!strings.Contains(textOut.String(), wantTS) {
			t.Fatalf("text mode: code=%d stderr=%q stdout=%q", textCode, textErr.String(), textOut.String())
		}

		var jsonOut, jsonErr bytes.Buffer
		jsonCode := runTelemetryWithDependencies(
			[]string{"--adapter", codex.AdapterID, "--source", path, "--json"},
			&jsonOut, &jsonErr, codex.Adapter{}, telemetryTestTime,
		)
		if jsonCode != 0 || jsonErr.Len() != 0 {
			t.Fatalf("json mode: code=%d stderr=%q", jsonCode, jsonErr.String())
		}
		var result report.Envelope[telemetryPayload]
		if err := json.Unmarshal(jsonOut.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Status != report.StatusOK || result.Data == nil || result.Data.Observation == nil ||
			result.Data.Observation.ObservedAt.Format(time.RFC3339Nano) != wantTS {
			t.Fatalf("unexpected JSON ok report: %+v", result)
		}
	})
}
