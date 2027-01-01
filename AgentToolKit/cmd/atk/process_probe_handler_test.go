package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/platform"
	"agentfoundry.local/agenttoolkit/internal/report"
)

type processHandlerCollector struct {
	info         platform.ProcessInfo
	err          error
	calls        int
	requestedPID int
}

func (c *processHandlerCollector) CollectProcess(
	pid int,
) (platform.ProcessInfo, error) {
	c.calls++
	c.requestedPID = pid
	return c.info, c.err
}

type processHandlerFailWriter struct {
	err   error
	calls int
}

func (w *processHandlerFailWriter) Write(
	p []byte,
) (int, error) {
	w.calls++
	return 0, w.err
}

func TestProcessProbeHandler(t *testing.T) {
	observed := time.Date(
		2026, 12, 29, 17, 30, 0, 0, time.UTC,
	)

	started := observed.Add(-time.Minute)
	present := true
	absent := false
	parent := 100
	name := "example"
	elapsed := int64(60000)

	complete := platform.ProcessInfo{
		ObservedAt: observed,
		PID:        1234,
		Exists:     &present,
		ParentPID:  &parent,
		Name:       &name,
		StartedAt:  &started,
		ElapsedMS:  &elapsed,
	}

	missing := complete
	missing.ElapsedMS = nil

	notPresent := complete
	notPresent.Exists = &absent

	unknown := complete
	unknown.Exists = nil

	foreign := complete
	foreign.PID = 4343

	noTimestamp := complete
	noTimestamp.ObservedAt = time.Time{}

	cleanupErr := errors.New("cleanup failed")
	collectionErr := errors.New("collection failed")

	cases := []struct {
		name       string
		args       []string
		info       platform.ProcessInfo
		err        error
		exit       int
		calls      int
		status     report.Status
		jsonOutput bool
		help       bool
	}{
		{
			name:   "complete_text",
			args:   []string{"--pid", "1234"},
			info:   complete,
			calls:  1,
			status: report.StatusOK,
		},
		{
			name:       "complete_json",
			args:       []string{"--pid", "1234", "--json"},
			info:       complete,
			calls:      1,
			status:     report.StatusOK,
			jsonOutput: true,
		},
		{
			name:       "json_first",
			args:       []string{"--json", "--pid", "1234"},
			info:       complete,
			calls:      1,
			status:     report.StatusOK,
			jsonOutput: true,
		},
		{
			name:       "confirmed_absence",
			args:       []string{"--pid", "1234", "--json"},
			info:       notPresent,
			calls:      1,
			status:     report.StatusOK,
			jsonOutput: true,
		},
		{
			name:       "partial_metadata",
			args:       []string{"--pid", "1234", "--json"},
			info:       missing,
			exit:       1,
			calls:      1,
			status:     report.StatusPartial,
			jsonOutput: true,
		},
		{
			name:       "cleanup_failure",
			args:       []string{"--pid", "1234", "--json"},
			info:       complete,
			err:        cleanupErr,
			exit:       1,
			calls:      1,
			status:     report.StatusPartial,
			jsonOutput: true,
		},
		{
			name:       "absence_cleanup_failure",
			args:       []string{"--pid", "1234", "--json"},
			info:       notPresent,
			err:        cleanupErr,
			exit:       1,
			calls:      1,
			status:     report.StatusPartial,
			jsonOutput: true,
		},
		{
			name:       "unknown_without_error",
			args:       []string{"--pid", "1234", "--json"},
			info:       unknown,
			exit:       1,
			calls:      1,
			status:     report.StatusError,
			jsonOutput: true,
		},
		{
			name:       "unknown_with_error",
			args:       []string{"--pid", "1234", "--json"},
			info:       unknown,
			err:        collectionErr,
			exit:       1,
			calls:      1,
			status:     report.StatusError,
			jsonOutput: true,
		},
		{
			name:       "identity_mismatch",
			args:       []string{"--pid", "1234", "--json"},
			info:       foreign,
			exit:       1,
			calls:      1,
			status:     report.StatusError,
			jsonOutput: true,
		},
		{
			name:       "timestamp_fallback",
			args:       []string{"--pid", "1234", "--json"},
			info:       noTimestamp,
			exit:       1,
			calls:      1,
			status:     report.StatusPartial,
			jsonOutput: true,
		},
		{
			name: "long_help",
			args: []string{"--help"},
			help: true,
		},
		{
			name: "short_help",
			args: []string{"-h"},
			help: true,
		},
		{
			name: "missing_pid",
			args: []string{"--json"},
			exit: 2,
		},
		{
			name: "invalid_pid",
			args: []string{"--pid", "0"},
			exit: 2,
		},
		{
			name: "duplicate_option",
			args: []string{"--pid", "1234", "--json", "--json"},
			exit: 2,
		},
		{
			name: "unknown_option",
			args: []string{"--pid", "1234", "--unknown"},
			exit: 2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			collector := &processHandlerCollector{
				info: tc.info,
				err:  tc.err,
			}

			var stdout, stderr bytes.Buffer

			exit := runProcessProbeWithCollector(
				tc.args, &stdout, &stderr, collector,
			)

			if exit != tc.exit {
				t.Fatalf(
					"exit = %d; want %d; stdout=%q stderr=%q",
					exit, tc.exit, stdout.String(), stderr.String(),
				)
			}

			if collector.calls != tc.calls {
				t.Fatalf(
					"collector calls = %d; want %d",
					collector.calls, tc.calls,
				)
			}

			if tc.calls == 1 &&
				collector.requestedPID != 1234 {
				t.Fatal("incorrect PID passed to collector")
			}

			if tc.exit == 2 {
				if stdout.Len() != 0 ||
					!strings.Contains(stderr.String(), "Error:") {
					t.Fatal("incorrect syntax-error output routing")
				}
				return
			}

			if stderr.Len() != 0 {
				t.Fatalf(
					"unexpected stderr: %q",
					stderr.String(),
				)
			}

			if tc.help {
				if !strings.Contains(
					stdout.String(),
					"Usage: atk process-probe",
				) {
					t.Fatal("help text missing")
				}
				return
			}

			if tc.jsonOutput {
				var decoded report.Envelope[processPayload]

				if err := json.Unmarshal(
					stdout.Bytes(), &decoded,
				); err != nil {
					t.Fatalf("invalid JSON report: %v", err)
				}

				if decoded.Status != tc.status ||
					decoded.Data == nil ||
					decoded.Data.PID != 1234 ||
					decoded.Tool != "process-probe" {
					t.Fatalf("incorrect report: %+v", decoded)
				}
			} else {
				if !strings.Contains(
					stdout.String(), "PID:          1234\n",
				) ||
					!strings.Contains(
						stdout.String(), "Exists:       true\n",
					) {
					t.Fatal("expected text observation missing")
				}
			}
		})
	}

	t.Run("diagnostic_text_safety", func(t *testing.T) {
		raw := "failure\x1b[31m\nStatus: forged\u202e"

		collector := &processHandlerCollector{
			info: complete,
			err:  errors.New(raw),
		}

		var stdout, stderr bytes.Buffer

		exit := runProcessProbeWithCollector(
			[]string{"--pid", "1234"},
			&stdout, &stderr, collector,
		)

		output := stdout.String()

		if exit != 1 ||
			collector.calls != 1 ||
			stderr.Len() != 0 {
			t.Fatal("incorrect diagnostic execution result")
		}

		if strings.ContainsRune(output, '\x1b') ||
			strings.ContainsRune(output, '\u202e') ||
			strings.Contains(output, "\nStatus: forged") {
			t.Fatal("unsafe diagnostic reached terminal")
		}

		if !strings.Contains(
			output,
			`failure\x1b[31m\nStatus: forged\u202e`,
		) {
			t.Fatal("escaped diagnostic missing")
		}
	})

	t.Run("diagnostic_json_roundtrip", func(t *testing.T) {
		raw := "failure\x1b[31m\n\u202e\\end"

		collector := &processHandlerCollector{
			info: complete,
			err:  errors.New(raw),
		}

		var stdout, stderr bytes.Buffer

		exit := runProcessProbeWithCollector(
			[]string{"--pid", "1234", "--json"},
			&stdout, &stderr, collector,
		)

		if exit != 1 ||
			collector.calls != 1 ||
			stderr.Len() != 0 {
			t.Fatal("incorrect JSON diagnostic result")
		}

		var decoded report.Envelope[processPayload]

		if err := json.Unmarshal(
			stdout.Bytes(), &decoded,
		); err != nil {
			t.Fatal(err)
		}

		if len(decoded.Issues) != 1 ||
			decoded.Issues[0].Message != raw {
			t.Fatal("original JSON diagnostic was not preserved")
		}
	})

	writerCases := []struct {
		name  string
		args  []string
		calls int
	}{
		{
			name:  "text_output_failure",
			args:  []string{"--pid", "1234"},
			calls: 1,
		},
		{
			name:  "json_output_failure",
			args:  []string{"--pid", "1234", "--json"},
			calls: 1,
		},
		{
			name: "help_output_failure",
			args: []string{"--help"},
		},
	}

	for _, tc := range writerCases {
		t.Run(tc.name, func(t *testing.T) {
			collector := &processHandlerCollector{
				info: complete,
			}

			writer := &processHandlerFailWriter{
				err: errors.New("synthetic writer failure"),
			}

			var stderr bytes.Buffer

			exit := runProcessProbeWithCollector(
				tc.args, writer, &stderr, collector,
			)

			if exit != 1 ||
				collector.calls != tc.calls ||
				writer.calls == 0 {
				t.Fatal("incorrect writer-failure handling")
			}

			if !strings.Contains(
				stderr.String(), "report output failed",
			) ||
				!strings.Contains(
					stderr.String(), "synthetic writer failure",
				) {
				t.Fatal("writer diagnostic missing")
			}
		})
	}

	t.Run("output_failure_diagnostic_safety", func(t *testing.T) {
		collector := &processHandlerCollector{
			info: complete,
		}

		writer := &processHandlerFailWriter{
			err: errors.New("failure\x1b[31m\nforged"),
		}

		var stderr bytes.Buffer

		exit := runProcessProbeWithCollector(
			[]string{"--pid", "1234"},
			writer, &stderr, collector,
		)

		if exit != 1 || collector.calls != 1 {
			t.Fatal("incorrect writer-failure result")
		}

		output := stderr.String()

		if strings.ContainsRune(output, '\x1b') ||
			strings.Contains(output, "\nforged") ||
			!strings.Contains(output, `failure\x1b[31m\nforged`) {
			t.Fatal("unsafe writer diagnostic")
		}
	})

	t.Run("help_failure_diagnostic_safety", func(t *testing.T) {
		collector := &processHandlerCollector{}

		writer := &processHandlerFailWriter{
			err: errors.New("failure\x1b[31m\nforged\u202e"),
		}

		var stderr bytes.Buffer

		exit := runProcessProbeWithCollector(
			[]string{"--help"},
			writer, &stderr, collector,
		)

		if exit != 1 ||
			collector.calls != 0 ||
			writer.calls == 0 {
			t.Fatal("incorrect help-output failure result")
		}

		output := stderr.String()

		if strings.ContainsRune(output, '\x1b') ||
			strings.ContainsRune(output, '\u202e') ||
			strings.Contains(output, "\nforged") ||
			!strings.Contains(output, `failure\x1b[31m\nforged\u202e`) {
			t.Errorf("HELP_DIAGNOSTIC_SAFETY: unsafe diagnostic: %q", output)
		}
	})

	t.Run("syntax_diagnostic_writer_failure", func(t *testing.T) {
		collector := &processHandlerCollector{}

		writer := &processHandlerFailWriter{
			err: io.ErrClosedPipe,
		}

		var stdout bytes.Buffer

		exit := runProcessProbeWithCollector(
			[]string{"--pid", "0"},
			&stdout, writer, collector,
		)

		if exit != 2 ||
			collector.calls != 0 ||
			stdout.Len() != 0 ||
			writer.calls == 0 {
			t.Fatal("syntax failure semantics changed")
		}
	})
}
