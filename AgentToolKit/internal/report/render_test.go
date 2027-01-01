package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"
)

type renderPayload struct {
	Hostname string `json:"hostname"`
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestRender(t *testing.T) {
	observed := time.Date(
		2026, 12, 28, 18, 0, 0, 0, time.UTC,
	)

	result := New(
		"system-probe",
		"0.1",
		observed,
		renderPayload{Hostname: "test-host"},
	)

	renderData := func(w io.Writer, data renderPayload) error {
		_, err := fmt.Fprintf(w, "Hostname:   %s\n", data.Hostname)
		return err
	}

	t.Run("JSON output", func(t *testing.T) {
		var buf bytes.Buffer

		if err := WriteJSON(&buf, result); err != nil {
			t.Fatal(err)
		}

		if !json.Valid(buf.Bytes()) {
			t.Fatal("invalid JSON output")
		}

		var decoded Envelope[renderPayload]

		if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
			t.Fatal(err)
		}

		if decoded.Data == nil ||
			decoded.Data.Hostname != "test-host" ||
			decoded.Status != StatusOK ||
			decoded.Tool != result.Tool ||
			decoded.ToolVersion != result.ToolVersion ||
			decoded.SchemaVersion != result.SchemaVersion ||
			!decoded.ObservedAt.Equal(result.ObservedAt) ||
			decoded.Issues == nil ||
			len(decoded.Issues) != 0 {
			t.Fatal("incorrect decoded report")
		}
	})

	t.Run("text output", func(t *testing.T) {
		var buf bytes.Buffer

		if err := WriteText(&buf, result, renderData); err != nil {
			t.Fatal(err)
		}

		expected := []string{
			"Tool:       system-probe",
			"Version:    0.1",
			"Schema:     1.0",
			"Observed:   2026-12-28T18:00:00Z",
			"Status:     ok",
			"Hostname:   test-host",
		}

		for _, value := range expected {
			if !strings.Contains(buf.String(), value) {
				t.Errorf("missing text: %q", value)
			}
		}
	})

	t.Run("issue output", func(t *testing.T) {
		var buf bytes.Buffer

		partial := result
		partial.Status = StatusPartial
		partial.Issues = []Issue{
			{
				Code:    "unavailable",
				Field:   "memory",
				Message: "measurement unavailable",
			},
		}

		if err := WriteText(&buf, partial, renderData); err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(buf.String(), "Status:     partial") ||
			!strings.Contains(buf.String(),
				"[unavailable] memory: measurement unavailable") {
			t.Fatal("missing issue information")
		}
	})

	t.Run("JSON writer failure", func(t *testing.T) {
		err := WriteJSON(failingWriter{}, result)

		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("text writer failure", func(t *testing.T) {
		err := WriteText(failingWriter{}, result, renderData)

		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("missing payload renderer", func(t *testing.T) {
		var buf bytes.Buffer

		if err := WriteText(&buf, result, nil); err == nil {
			t.Fatal("expected renderer error")
		}

		if buf.Len() != 0 {
			t.Fatal("unexpected partial output")
		}
	})

	t.Run("payload renderer failure", func(t *testing.T) {
		var buf bytes.Buffer
		expected := errors.New("render failed")

		fail := func(w io.Writer, data renderPayload) error {
			fmt.Fprintln(w, "incomplete data")
			return expected
		}

		err := WriteText(&buf, result, fail)

		if !errors.Is(err, expected) {
			t.Fatalf("unexpected error: %v", err)
		}

		if buf.Len() != 0 {
			t.Fatal("unexpected partial output")
		}
	})
}
