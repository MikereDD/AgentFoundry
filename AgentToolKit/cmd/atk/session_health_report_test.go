package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/report"
	"agentfoundry.local/agenttoolkit/internal/session"
)

func healthReportFixture(compare bool) sessionHealthExecution {
	request := healthTestOptions(0).request
	stamp := healthTestStamp()
	first := healthTestObservation(request, stamp)

	result := sessionHealthExecution{
		RequestedPID: request.PID,
		First:        &first,
		Issues:       []session.ObservationIssue{},
	}

	if compare {
		second := healthTestObservation(
			request, stamp.Add(time.Second),
		)

		second.Process.StartedAt =
			healthTestPtr(*first.Process.StartedAt)

		second.Process.ElapsedMS =
			healthTestPtr(int64(3601000))

		result.IntervalMS = healthTestPtr(int64(1000))
		result.Second = &second

		healthReportRecompare(&result)
	}

	return result
}

func healthReportRecompare(result *sessionHealthExecution) {
	comparison := session.CompareObservations(
		*result.First,
		*result.Second,
		session.ComparisonContext{
			CommonExecutionContext: true,
		},
	)

	result.Comparison = &comparison
}

func healthReportAbsentProcess(observation *session.Observation) {
	p := observation.Process

	p.Exists = healthTestPtr(false)
	p.ParentPID = nil
	p.Name = nil
	p.StartedAt = nil
	p.ElapsedMS = nil
}

func healthReportAbsentActivity(observation *session.Observation) {
	a := &observation.Activity[0]

	a.Exists = healthTestPtr(false)
	a.SizeBytes = nil
	a.ModifiedAt = nil
}

func TestSessionHealthReportClassification(t *testing.T) {
	tests := []struct {
		name    string
		compare bool
		modify  func(*sessionHealthExecution)
		want    report.Status
	}{
		{
			"complete_single", false, nil,
			report.StatusOK,
		},
		{
			"complete_comparison", true, nil,
			report.StatusOK,
		},
		{
			"confirmed_process_absence", false,
			func(e *sessionHealthExecution) {
				healthReportAbsentProcess(e.First)
			},
			report.StatusOK,
		},
		{
			"process_disappeared", true,
			func(e *sessionHealthExecution) {
				healthReportAbsentProcess(e.Second)
				healthReportRecompare(e)
			},
			report.StatusOK,
		},
		{
			"process_appeared", true,
			func(e *sessionHealthExecution) {
				healthReportAbsentProcess(e.First)
				healthReportRecompare(e)
			},
			report.StatusOK,
		},
		{
			"process_still_absent", true,
			func(e *sessionHealthExecution) {
				healthReportAbsentProcess(e.First)
				healthReportAbsentProcess(e.Second)
				healthReportRecompare(e)
			},
			report.StatusOK,
		},
		{
			"process_identity_changed", true,
			func(e *sessionHealthExecution) {
				e.Second.Process.StartedAt =
					healthTestPtr(
						healthTestStamp().Add(-time.Minute),
					)
				healthReportRecompare(e)
			},
			report.StatusOK,
		},
		{
			"activity_unchanged", true,
			func(e *sessionHealthExecution) {
				e.Second.Activity[0].ModifiedAt =
					healthTestPtr(
						*e.First.Activity[0].ModifiedAt,
					)
				healthReportRecompare(e)
			},
			report.StatusOK,
		},
		{
			"activity_grew", true,
			func(e *sessionHealthExecution) {
				e.Second.Activity[0].SizeBytes =
					healthTestPtr(int64(8192))
				healthReportRecompare(e)
			},
			report.StatusOK,
		},
		{
			"activity_shrank", true,
			func(e *sessionHealthExecution) {
				e.Second.Activity[0].SizeBytes =
					healthTestPtr(int64(0))
				healthReportRecompare(e)
			},
			report.StatusOK,
		},
		{
			"activity_absent", false,
			func(e *sessionHealthExecution) {
				healthReportAbsentActivity(e.First)
			},
			report.StatusOK,
		},
		{
			"activity_disappeared", true,
			func(e *sessionHealthExecution) {
				healthReportAbsentActivity(e.Second)
				healthReportRecompare(e)
			},
			report.StatusOK,
		},
		{
			"activity_appeared", true,
			func(e *sessionHealthExecution) {
				healthReportAbsentActivity(e.First)
				healthReportRecompare(e)
			},
			report.StatusOK,
		},
		{
			"activity_still_absent", true,
			func(e *sessionHealthExecution) {
				healthReportAbsentActivity(e.First)
				healthReportAbsentActivity(e.Second)
				healthReportRecompare(e)
			},
			report.StatusOK,
		},
		{
			"system_unavailable", false,
			func(e *sessionHealthExecution) {
				e.First.System = nil
			},
			report.StatusPartial,
		},
		{
			"process_unavailable", false,
			func(e *sessionHealthExecution) {
				e.First.Process = nil
			},
			report.StatusPartial,
		},
		{
			"process_existence_unknown", false,
			func(e *sessionHealthExecution) {
				healthReportAbsentProcess(e.First)
				e.First.Process.Exists = nil
			},
			report.StatusPartial,
		},
		{
			"process_metadata_missing", false,
			func(e *sessionHealthExecution) {
				e.First.Process.Name = nil
			},
			report.StatusPartial,
		},
		{
			"activity_existence_unknown", false,
			func(e *sessionHealthExecution) {
				healthReportAbsentActivity(e.First)
				e.First.Activity[0].Exists = nil
				e.First.Activity[0].Provenance =
					session.ProvenanceUnavailable
			},
			report.StatusPartial,
		},
		{
			"activity_metadata_missing", false,
			func(e *sessionHealthExecution) {
				e.First.Activity[0].SizeBytes = nil
			},
			report.StatusPartial,
		},
		{
			"observation_timestamp_missing", false,
			func(e *sessionHealthExecution) {
				e.First.ObservedAt = time.Time{}
			},
			report.StatusPartial,
		},
		{
			"observation_pid_mismatch", false,
			func(e *sessionHealthExecution) {
				e.First.RequestedPID = 9999
			},
			report.StatusPartial,
		},
		{
			"observation_source_issue", false,
			func(e *sessionHealthExecution) {
				e.First.Issues = append(
					e.First.Issues,
					session.ObservationIssue{
						Source:  "process",
						Code:    "injected",
						Message: "source issue",
					},
				)
			},
			report.StatusPartial,
		},
		{
			"execution_issue", false,
			func(e *sessionHealthExecution) {
				e.Issues = append(
					e.Issues,
					session.ObservationIssue{
						Source:  "execution",
						Code:    "injected",
						Message: "execution issue",
					},
				)
			},
			report.StatusPartial,
		},
		{
			"second_observation_missing", true,
			func(e *sessionHealthExecution) {
				e.Second = nil
				e.Comparison = nil
			},
			report.StatusPartial,
		},
		{
			"comparison_missing", true,
			func(e *sessionHealthExecution) {
				e.Comparison = nil
			},
			report.StatusPartial,
		},
		{
			"incompatible_context", true,
			func(e *sessionHealthExecution) {
				e.Second.System.Hostname = "different-host"
				healthReportRecompare(e)
			},
			report.StatusPartial,
		},
		{
			"process_identity_unverified", true,
			func(e *sessionHealthExecution) {
				e.Second.Process.StartedAt = nil
				healthReportRecompare(e)
			},
			report.StatusPartial,
		},
		{
			"activity_comparison_incomplete", true,
			func(e *sessionHealthExecution) {
				e.Second.Activity[0].SizeBytes = nil
				e.Second.Activity[0].ModifiedAt = nil
				healthReportRecompare(e)
			},
			report.StatusPartial,
		},
		{
			"activity_inventory_mismatch", true,
			func(e *sessionHealthExecution) {
				e.Second.Activity = nil
				healthReportRecompare(e)
			},
			report.StatusPartial,
		},
		{
			"unexpected_comparison", true,
			func(e *sessionHealthExecution) {
				e.IntervalMS = nil
			},
			report.StatusPartial,
		},
		{
			"first_observation_missing", false,
			func(e *sessionHealthExecution) {
				e.First = nil
			},
			report.StatusError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			execution := healthReportFixture(tc.compare)

			if tc.modify != nil {
				tc.modify(&execution)
			}

			got := buildSessionHealthReport(
				execution, nil, healthTestStamp(),
			)

			if got.Status != tc.want {
				t.Fatalf(
					"status: got %s, want %s; issues: %+v",
					got.Status, tc.want, got.Issues,
				)
			}

			if got.Data == nil {
				t.Fatal("execution evidence lost")
			}

			wantExit := 1

			if tc.want == report.StatusOK {
				wantExit = 0

				if len(got.Issues) != 0 {
					t.Fatalf(
						"unexpected issues: %+v",
						got.Issues,
					)
				}
			} else if len(got.Issues) == 0 {
				t.Fatal("incomplete report has no issues")
			}

			if sessionHealthReportExitCode(got.Status) != wantExit {
				t.Fatal("incorrect exit-code mapping")
			}
		})
	}
}

func TestSessionHealthReportContract(t *testing.T) {
	t.Run("fatal_execution_error", func(t *testing.T) {
		got := buildSessionHealthReport(
			healthReportFixture(false),
			errors.New("injected execution failure"),
			healthTestStamp(),
		)

		if got.Status != report.StatusError ||
			len(got.Issues) == 0 ||
			got.Issues[0].Code != "execution_failed" {
			t.Fatalf("unexpected report: %+v", got)
		}
	})

	t.Run("error_severity_not_downgraded", func(t *testing.T) {
		execution := healthReportFixture(false)
		execution.First.System = nil

		got := buildSessionHealthReport(
			execution,
			errors.New("injected execution failure"),
			time.Time{},
		)

		if got.Status != report.StatusError ||
			len(got.Issues) < 3 {
			t.Fatalf("unexpected report: %+v", got)
		}
	})

	t.Run("generation_timestamp_missing", func(t *testing.T) {
		got := buildSessionHealthReport(
			healthReportFixture(false),
			nil,
			time.Time{},
		)

		if got.Status != report.StatusPartial ||
			len(got.Issues) == 0 ||
			got.Issues[0].Code != "report_timestamp_unavailable" {
			t.Fatalf("unexpected report: %+v", got)
		}
	})

	t.Run("envelope_metadata", func(t *testing.T) {
		stamp := healthTestStamp().In(
			time.FixedZone("test", -21600),
		)

		got := buildSessionHealthReport(
			healthReportFixture(false), nil, stamp,
		)

		if got.SchemaVersion != "1.0" ||
			got.Tool != "session-health" ||
			got.ToolVersion != version ||
			!got.ObservedAt.Equal(stamp) ||
			got.ObservedAt.Location() != time.UTC {
			t.Fatalf("incorrect envelope: %+v", got)
		}
	})

	t.Run("unknown_status_fails_closed", func(t *testing.T) {
		if sessionHealthReportExitCode(
			report.Status("unknown"),
		) != 1 {
			t.Fatal("unknown status accepted")
		}
	})
}

func TestSessionHealthReportRendering(t *testing.T) {
	t.Run("single_text", func(t *testing.T) {
		result := buildSessionHealthReport(
			healthReportFixture(false),
			nil,
			healthTestStamp(),
		)

		var buf bytes.Buffer

		if err := writeSessionHealthText(&buf, result); err != nil {
			t.Fatal(err)
		}

		output := buf.String()

		for _, expected := range []string{
			"session-health",
			"Requested PID: 1234",
			"Requested interval: not requested",
			"First observation:",
			"Host: test-host",
			"Exists: true",
			"Name: reviewer",
			"Size (bytes): 4096",
			"Provenance: observed",
			"not agent health",
		} {
			if !strings.Contains(output, expected) {
				t.Errorf("missing text: %q", expected)
			}
		}

		if strings.Contains(output, "Second observation:") ||
			strings.Contains(output, "\nComparison:") {
			t.Fatal("unexpected comparison output")
		}
	})

	t.Run("comparison_text", func(t *testing.T) {
		execution := healthReportFixture(true)

		execution.Second.Activity[0].SizeBytes =
			healthTestPtr(int64(0))

		healthReportRecompare(&execution)

		result := buildSessionHealthReport(
			execution, nil, healthTestStamp(),
		)

		var buf bytes.Buffer

		if err := writeSessionHealthText(&buf, result); err != nil {
			t.Fatal(err)
		}

		for _, expected := range []string{
			"Requested interval (ms): 1000",
			"Second observation:",
			"Comparison:",
			"Context: compatible",
			"Identity matched: true",
			"Provenance: derived",
			"Size (bytes): 0",
			"Size delta (bytes): -4096",
			"Metadata changed: true",
		} {
			if !strings.Contains(buf.String(), expected) {
				t.Errorf("missing text: %q", expected)
			}
		}
	})

	t.Run("absence_distinct_from_unknown", func(t *testing.T) {
		execution := healthReportFixture(false)

		healthReportAbsentProcess(execution.First)

		execution.First.Activity[0].Exists = nil
		execution.First.Activity[0].SizeBytes = nil
		execution.First.Activity[0].ModifiedAt = nil

		result := buildSessionHealthReport(
			execution, nil, healthTestStamp(),
		)

		var buf bytes.Buffer

		if err := writeSessionHealthText(&buf, result); err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(buf.String(), "Exists: false") ||
			!strings.Contains(buf.String(), "Exists: unavailable") {
			t.Fatal("absence and unknown were conflated")
		}
	})

	t.Run("missing_observations", func(t *testing.T) {
		execution := healthReportFixture(true)
		execution.First = nil
		execution.Second = nil
		execution.Comparison = nil

		result := buildSessionHealthReport(
			execution, nil, healthTestStamp(),
		)

		var buf bytes.Buffer

		if err := writeSessionHealthText(&buf, result); err != nil {
			t.Fatal(err)
		}

		for _, expected := range []string{
			"First observation:\n  unavailable",
			"Second observation:\n  unavailable",
			"Comparison:\n  unavailable",
		} {
			if !strings.Contains(buf.String(), expected) {
				t.Errorf("missing text: %q", expected)
			}
		}
	})

	t.Run("terminal_escaping_and_json_preservation", func(t *testing.T) {
		execution := healthReportFixture(false)

		hostile := "sample\x1b[31m\r\n\t\u202e\u2028"

		execution.First.System.Hostname = hostile
		execution.First.Process.Name = healthTestPtr(hostile)
		execution.First.Activity[0].Path = hostile

		execution.First.Issues = append(
			execution.First.Issues,
			session.ObservationIssue{
				Source:  hostile,
				Code:    hostile,
				Message: hostile,
			},
		)

		result := buildSessionHealthReport(
			execution,
			errors.New(hostile),
			healthTestStamp(),
		)

		before, err := json.Marshal(result)

		if err != nil {
			t.Fatal(err)
		}

		var buf bytes.Buffer

		if err := writeSessionHealthText(&buf, result); err != nil {
			t.Fatal(err)
		}

		output := buf.String()

		for _, forbidden := range []string{
			"\x1b", "\r", "\t", "\u202e", "\u2028",
		} {
			if strings.Contains(output, forbidden) {
				t.Errorf(
					"unescaped character: %q",
					forbidden,
				)
			}
		}

		if !strings.Contains(output, safeProcessText(hostile)) {
			t.Fatal("escaped evidence missing")
		}

		after, err := json.Marshal(result)

		if err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(before, after) {
			t.Fatal("text rendering mutated report evidence")
		}

		var jsonOutput bytes.Buffer

		if err := report.WriteJSON(&jsonOutput, result); err != nil {
			t.Fatal(err)
		}

		var decoded report.Envelope[sessionHealthExecution]

		if err := json.Unmarshal(
			jsonOutput.Bytes(), &decoded,
		); err != nil {
			t.Fatal(err)
		}

		if decoded.Data == nil ||
			decoded.Data.First == nil ||
			decoded.Data.First.System.Hostname != hostile ||
			*decoded.Data.First.Process.Name != hostile ||
			decoded.Data.First.Activity[0].Path != hostile ||
			decoded.Issues[0].Message != hostile {
			t.Fatal("JSON did not preserve original values")
		}
	})

	t.Run("json_null_and_empty_values", func(t *testing.T) {
		result := buildSessionHealthReport(
			healthReportFixture(false),
			nil,
			healthTestStamp(),
		)

		var buf bytes.Buffer

		if err := report.WriteJSON(&buf, result); err != nil {
			t.Fatal(err)
		}

		var decoded struct {
			Data   map[string]json.RawMessage `json:"data"`
			Issues json.RawMessage            `json:"issues"`
		}

		if err := json.Unmarshal(
			buf.Bytes(), &decoded,
		); err != nil {
			t.Fatal(err)
		}

		for _, key := range []string{
			"interval_ms", "second", "comparison",
		} {
			if string(decoded.Data[key]) != "null" {
				t.Errorf("expected null: %s", key)
			}
		}

		if string(decoded.Data["issues"]) != "[]" ||
			string(decoded.Issues) != "[]" {
			t.Fatal("empty issue arrays not preserved")
		}
	})

	t.Run("text_writer_failure", func(t *testing.T) {
		result := buildSessionHealthReport(
			healthReportFixture(false),
			nil,
			healthTestStamp(),
		)

		if err := writeSessionHealthText(
			probeFailingWriter{}, result,
		); err == nil {
			t.Fatal("text writer failure ignored")
		}
	})

	t.Run("json_writer_failure", func(t *testing.T) {
		result := buildSessionHealthReport(
			healthReportFixture(false),
			nil,
			healthTestStamp(),
		)

		if err := report.WriteJSON(
			probeFailingWriter{}, result,
		); err == nil {
			t.Fatal("JSON writer failure ignored")
		}
	})

	t.Run("deterministic_rendering", func(t *testing.T) {
		result := buildSessionHealthReport(
			healthReportFixture(true),
			nil,
			healthTestStamp(),
		)

		var first, second bytes.Buffer

		if err := writeSessionHealthText(&first, result); err != nil {
			t.Fatal(err)
		}

		if err := writeSessionHealthText(&second, result); err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(first.Bytes(), second.Bytes()) {
			t.Fatal("text output is not deterministic")
		}
	})
}

type expectedIssueKey struct {
	code  string
	field string
}

func validateComparisonOnlyReport(
	got report.Envelope[sessionHealthExecution],
	wantStatus report.Status,
	wantExit int,
	wantIssues []expectedIssueKey,
) error {
	if got.Status != wantStatus {
		return errors.New("unexpected report status")
	}

	if sessionHealthReportExitCode(got.Status) != wantExit {
		return errors.New("unexpected exit code")
	}

	for _, issue := range got.Issues {
		if issue.Code == "observation_incomplete" {
			return errors.New("unexpected observation_incomplete diagnostic")
		}
	}

	if len(got.Issues) != len(wantIssues) {
		return errors.New("unexpected issue count")
	}

	for i, want := range wantIssues {
		if got.Issues[i].Code != want.code || got.Issues[i].Field != want.field {
			return errors.New("unexpected issue code or field")
		}
	}

	return nil
}

func TestC05SessionHealthComparisonOnlyDiagnostics(t *testing.T) {
	t.Run("clean_successful_comparison_control", func(t *testing.T) {
		execution := healthReportFixture(true)
		got := buildSessionHealthReport(execution, nil, healthTestStamp())

		if err := validateComparisonOnlyReport(got, report.StatusOK, 0, nil); err != nil {
			t.Fatalf("%v; status=%s issues=%+v", err, got.Status, got.Issues)
		}
	})

	t.Run("process_comparison_only_equal_nested_timestamp", func(t *testing.T) {
		execution := healthReportFixture(true)
		// Aggregate observations remain strictly ordered and complete;
		// only nested process timestamps are equal, causing a process comparison-only failure.
		execution.Second.Process.ObservedAt = execution.First.Process.ObservedAt
		healthReportRecompare(&execution)

		got := buildSessionHealthReport(execution, nil, healthTestStamp())

		want := []expectedIssueKey{
			{code: "process_comparison_incomplete", field: "comparison.process"},
		}
		if err := validateComparisonOnlyReport(got, report.StatusPartial, 1, want); err != nil {
			t.Fatalf("%v; status=%s issues=%+v", err, got.Status, got.Issues)
		}
	})

	t.Run("activity_comparison_only_equal_nested_timestamp", func(t *testing.T) {
		execution := healthReportFixture(true)
		// Aggregate observations remain strictly ordered and complete;
		// only nested activity timestamps are equal, causing an activity comparison-only failure.
		execution.Second.Activity[0].ObservedAt = healthTestPtr(*execution.First.Activity[0].ObservedAt)
		healthReportRecompare(&execution)

		got := buildSessionHealthReport(execution, nil, healthTestStamp())

		want := []expectedIssueKey{
			{code: "activity_comparison_incomplete", field: "comparison.activity[0]"},
		}
		if err := validateComparisonOnlyReport(got, report.StatusPartial, 1, want); err != nil {
			t.Fatalf("%v; status=%s issues=%+v", err, got.Status, got.Issues)
		}
	})

	t.Run("incompatible_context_comparison_only", func(t *testing.T) {
		execution := healthReportFixture(true)
		execution.Second.System.Hostname = "different-host"
		healthReportRecompare(&execution)

		got := buildSessionHealthReport(execution, nil, healthTestStamp())

		want := []expectedIssueKey{
			{code: "comparison_incomplete", field: "comparison"},
			{code: "process_comparison_incomplete", field: "comparison.process"},
		}
		if err := validateComparisonOnlyReport(got, report.StatusPartial, 1, want); err != nil {
			t.Fatalf("%v; status=%s issues=%+v", err, got.Status, got.Issues)
		}
	})

	t.Run("comparison_unavailable_with_complete_observations", func(t *testing.T) {
		execution := healthReportFixture(true)
		execution.Comparison = nil

		got := buildSessionHealthReport(execution, nil, healthTestStamp())

		want := []expectedIssueKey{
			{code: "comparison_unavailable", field: "comparison"},
		}
		if err := validateComparisonOnlyReport(got, report.StatusPartial, 1, want); err != nil {
			t.Fatalf("%v; status=%s issues=%+v", err, got.Status, got.Issues)
		}
	})

	t.Run("assertion_control_rejects_masked_observation_incomplete", func(t *testing.T) {
		masked := report.Envelope[sessionHealthExecution]{
			Status: report.StatusPartial,
			Issues: []report.Issue{
				{Code: "observation_incomplete", Field: "second", Message: "masked"},
			},
		}
		want := []expectedIssueKey{
			{code: "process_comparison_incomplete", field: "comparison.process"},
		}
		if err := validateComparisonOnlyReport(masked, report.StatusPartial, 1, want); err == nil {
			t.Fatal("strengthened assertion failed to reject masked observation_incomplete report")
		}
	})
}
