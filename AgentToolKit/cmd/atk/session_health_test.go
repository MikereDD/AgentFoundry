package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/report"
	"agentfoundry.local/agenttoolkit/internal/session"
)

func TestSessionHealthHandlerArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"help_long", []string{"--help"}, 0},
		{"help_short", []string{"-h"}, 0},
		{"missing_pid", nil, 2},
		{"invalid_pid", []string{"--pid", "0"}, 2},
		{"unknown_option", []string{"--unknown"}, 2},
		{"mixed_help", []string{"--help", "--json"}, 2},
		{"invalid_interval", []string{
			"--pid", "1234", "--interval", "61s",
		}, 2},
		{"duplicate_json", []string{
			"--pid", "1234", "--json", "--json",
		}, 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			collect := func(
				session.ObservationRequest,
			) (session.Observation, error) {
				t.Fatal("unexpected collection")
				return session.Observation{}, nil
			}

			wait := func(time.Duration) {
				t.Fatal("unexpected wait")
			}

			now := func() time.Time {
				t.Fatal("unexpected clock invocation")
				return time.Time{}
			}

			got := runSessionHealthWithDependencies(
				tc.args, &stdout, &stderr,
				collect, wait, now,
			)

			if got != tc.want {
				t.Fatalf("exit: got %d, want %d", got, tc.want)
			}

			if tc.want == 0 {
				for _, expected := range []string{
					"Usage: atk session-health",
					"--activity-path",
					"--interval",
					"--json",
					"not agent health",
				} {
					if !strings.Contains(
						stdout.String(), expected,
					) {
						t.Errorf("missing help: %q", expected)
					}
				}

				if stderr.Len() != 0 {
					t.Fatal("help emitted stderr")
				}
			} else {
				if stdout.Len() != 0 ||
					!strings.HasPrefix(stderr.String(), "Error: ") {
					t.Fatal("invalid argument output contract")
				}
			}
		})
	}
}

func TestSessionHealthHandlerSuccess(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		calls      int
		jsonOutput bool
		paths      []string
	}{
		{
			"single_text",
			[]string{"--pid", "1234"},
			1, false, []string{},
		},
		{
			"single_json",
			[]string{"--json", "--pid", "1234"},
			1, true, []string{},
		},
		{
			"activity_paths",
			[]string{
				"--pid", "1234",
				"--activity-path", "reviewer.log",
				"--activity-path", "evidence file.log",
				"--json",
			},
			1, true,
			[]string{"reviewer.log", "evidence file.log"},
		},
		{
			"comparison_text",
			[]string{
				"--pid", "1234", "--interval", "1s",
			},
			2, false, []string{},
		},
		{
			"comparison_json",
			[]string{
				"--pid", "1234", "--interval", "1s",
				"--activity-path", "reviewer.log",
				"--json",
			},
			2, true, []string{"reviewer.log"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var order []string
			calls := 0
			stamp := healthTestStamp()

			collect := func(
				request session.ObservationRequest,
			) (session.Observation, error) {
				if request.PID != 1234 ||
					!reflect.DeepEqual(
						request.ActivityPaths, tc.paths,
					) {
					t.Fatalf("unexpected request: %+v", request)
				}

				order = append(order, "collect")

				observation := healthTestObservation(
					request,
					stamp.Add(time.Duration(calls)*time.Second),
				)

				observation.Process.StartedAt =
					healthTestPtr(stamp.Add(-time.Hour))

				observation.Process.ElapsedMS =
					healthTestPtr(int64(3600000 + calls*1000))

				calls++

				return observation, nil
			}

			wait := func(interval time.Duration) {
				if interval != time.Second {
					t.Fatalf("unexpected interval: %s", interval)
				}

				order = append(order, "wait")
			}

			generated := stamp.Add(10 * time.Second)

			now := func() time.Time {
				order = append(order, "clock")
				return generated
			}

			got := runSessionHealthWithDependencies(
				tc.args, &stdout, &stderr,
				collect, wait, now,
			)

			if got != 0 || stderr.Len() != 0 {
				t.Fatalf(
					"exit=%d stdout=%s stderr=%s",
					got, stdout.String(), stderr.String(),
				)
			}

			wantOrder := []string{"collect", "clock"}

			if tc.calls == 2 {
				wantOrder = []string{
					"collect", "wait", "collect", "clock",
				}
			}

			if calls != tc.calls ||
				!reflect.DeepEqual(order, wantOrder) {
				t.Fatalf("unexpected execution order: %v", order)
			}

			if tc.jsonOutput {
				var decoded report.Envelope[sessionHealthExecution]

				if err := json.Unmarshal(
					stdout.Bytes(), &decoded,
				); err != nil {
					t.Fatal(err)
				}

				if decoded.Status != report.StatusOK ||
					decoded.Tool != "session-health" ||
					decoded.Data == nil ||
					decoded.Data.First == nil ||
					decoded.Data.RequestedPID != 1234 ||
					!decoded.ObservedAt.Equal(generated) {
					t.Fatalf("unexpected report: %+v", decoded)
				}

				if tc.calls == 2 {
					if decoded.Data.Second == nil ||
						decoded.Data.Comparison == nil ||
						decoded.Data.Comparison.Process == nil ||
						decoded.Data.Comparison.Process.IdentityMatched == nil ||
						!*decoded.Data.Comparison.Process.IdentityMatched {
						t.Fatal("comparison evidence missing")
					}
				} else if decoded.Data.Second != nil ||
					decoded.Data.Comparison != nil {
					t.Fatal("unexpected second observation")
				}
			} else {
				output := stdout.String()

				if !strings.Contains(output, "First observation:") ||
					!strings.Contains(output, "not agent health") {
					t.Fatal("incomplete text report")
				}

				if strings.Contains(output, "Second observation:") !=
					(tc.calls == 2) {
					t.Fatal("unexpected observation count")
				}
			}
		})
	}
}

func TestSessionHealthHandlerFailures(t *testing.T) {
	tests := []struct {
		name       string
		interval   bool
		mode       string
		wantStatus report.Status
		wantCalls  int
	}{
		{
			"first_collection_failure", false,
			"first_failure", report.StatusError, 1,
		},
		{
			"second_collection_failure", true,
			"second_failure", report.StatusPartial, 2,
		},
		{
			"partial_observation", false,
			"partial", report.StatusPartial, 1,
		},
		{
			"incompatible_context", true,
			"incompatible", report.StatusPartial, 2,
		},
		{
			"nil_collector", false,
			"nil_collector", report.StatusError, 0,
		},
		{
			"nil_wait", true,
			"nil_wait", report.StatusError, 0,
		},
		{
			"zero_generation_timestamp", false,
			"zero_clock", report.StatusPartial, 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			calls := 0
			stamp := healthTestStamp()

			args := []string{"--pid", "1234", "--json"}

			if tc.interval {
				args = append(args, "--interval", "1s")
			}

			var collect sessionHealthCollectFunc = func(
				request session.ObservationRequest,
			) (session.Observation, error) {
				calls++

				if tc.mode == "first_failure" ||
					(tc.mode == "second_failure" && calls == 2) {
					return session.Observation{},
						errors.New("injected collection failure")
				}

				observation := healthTestObservation(
					request,
					stamp.Add(time.Duration(calls)*time.Second),
				)

				observation.Process.StartedAt =
					healthTestPtr(stamp.Add(-time.Hour))

				if tc.mode == "partial" {
					observation.Process.Name = nil
				}

				if tc.mode == "incompatible" && calls == 2 {
					observation.System.Hostname = "different-host"
				}

				return observation, nil
			}

			wait := func(time.Duration) {}

			now := func() time.Time {
				if tc.mode == "zero_clock" {
					return time.Time{}
				}

				return stamp
			}

			if tc.mode == "nil_collector" {
				collect = nil
			}

			if tc.mode == "nil_wait" {
				wait = nil
			}

			got := runSessionHealthWithDependencies(
				args, &stdout, &stderr,
				collect, wait, now,
			)

			if got != 1 || calls != tc.wantCalls ||
				stderr.Len() != 0 {
				t.Fatalf(
					"exit=%d calls=%d stderr=%s",
					got, calls, stderr.String(),
				)
			}

			var decoded report.Envelope[sessionHealthExecution]

			if err := json.Unmarshal(
				stdout.Bytes(), &decoded,
			); err != nil {
				t.Fatal(err)
			}

			if decoded.Status != tc.wantStatus ||
				decoded.Data == nil ||
				len(decoded.Issues) == 0 {
				t.Fatalf("unexpected report: %+v", decoded)
			}
		})
	}
}

type healthHandlerFailingWriter struct{}

func (healthHandlerFailingWriter) Write(
	p []byte,
) (int, error) {
	return 0, errors.New("output\x1b[31m\r\nfailure")
}

func TestSessionHealthHandlerOutput(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		writer    io.Writer
		wantCalls int
	}{
		{
			"help_failure",
			[]string{"--help"},
			healthHandlerFailingWriter{}, 0,
		},
		{
			"text_failure",
			[]string{"--pid", "1234"},
			healthHandlerFailingWriter{}, 1,
		},
		{
			"json_failure",
			[]string{"--pid", "1234", "--json"},
			healthHandlerFailingWriter{}, 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			calls := 0

			collect := func(
				request session.ObservationRequest,
			) (session.Observation, error) {
				calls++

				return healthTestObservation(
					request, healthTestStamp(),
				), nil
			}

			got := runSessionHealthWithDependencies(
				tc.args, tc.writer, &stderr,
				collect, nil, healthTestStamp,
			)

			if got != 1 || calls != tc.wantCalls {
				t.Fatalf("exit=%d calls=%d", got, calls)
			}

			output := stderr.String()

			if !strings.Contains(
				output, "Error: report output failed:",
			) ||
				strings.ContainsAny(output, "\x1b\r") ||
				strings.Count(output, "\n") != 1 {
				t.Fatalf("unsafe output diagnostic: %q", output)
			}
		})
	}

	t.Run("missing_clock", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		collect := func(
			session.ObservationRequest,
		) (session.Observation, error) {
			t.Fatal("collection invoked without report clock")
			return session.Observation{}, nil
		}

		got := runSessionHealthWithDependencies(
			[]string{"--pid", "1234"},
			&stdout, &stderr,
			collect, nil, nil,
		)

		if got != 1 || stdout.Len() != 0 ||
			!strings.Contains(
				stderr.String(),
				"report generation clock unavailable",
			) {
			t.Fatal("missing clock contract violated")
		}
	})
}
