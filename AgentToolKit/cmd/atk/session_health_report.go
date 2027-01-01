package main

import (
	"fmt"
	"time"

	"agentfoundry.local/agenttoolkit/internal/report"
	"agentfoundry.local/agenttoolkit/internal/session"
)

func buildSessionHealthReport(
	execution sessionHealthExecution,
	executionErr error,
	generatedAt time.Time,
) report.Envelope[sessionHealthExecution] {
	result := report.New(
		"session-health",
		version,
		generatedAt,
		execution,
	)

	if executionErr != nil {
		result.Status = report.StatusError

		result.Issues = append(result.Issues, report.Issue{
			Code:    "execution_failed",
			Message: executionErr.Error(),
		})
	}

	if generatedAt.IsZero() {
		addSessionHealthReportIssue(
			&result,
			"report_timestamp_unavailable",
			"observed_at",
			"Report generation timestamp is unavailable.",
		)
	}

	if len(execution.Issues) > 0 {
		addSessionHealthReportIssue(
			&result,
			"execution_incomplete",
			"execution",
			"Execution contains source-specific issues.",
		)
	}

	if execution.First == nil {
		result.Status = report.StatusError

		addSessionHealthReportIssue(
			&result,
			"first_observation_unavailable",
			"first",
			"First observation is unavailable.",
		)

		return result
	}

	classifySessionHealthObservation(
		&result,
		"first",
		execution.First,
	)

	if execution.IntervalMS == nil {
		if execution.Second != nil ||
			execution.Comparison != nil {
			addSessionHealthReportIssue(
				&result,
				"unexpected_comparison",
				"comparison",
				"Comparison data exists without a requested interval.",
			)
		}

		return result
	}

	if execution.Second == nil {
		addSessionHealthReportIssue(
			&result,
			"second_observation_unavailable",
			"second",
			"Second observation is unavailable.",
		)
	} else {
		classifySessionHealthObservation(
			&result,
			"second",
			execution.Second,
		)
	}

	classifySessionHealthComparison(
		&result,
		execution.Comparison,
	)

	return result
}

func addSessionHealthReportIssue(
	result *report.Envelope[sessionHealthExecution],
	code, field, message string,
) {
	if result.Status == report.StatusOK {
		result.Status = report.StatusPartial
	}

	result.Issues = append(result.Issues, report.Issue{
		Code:    code,
		Field:   field,
		Message: message,
	})
}

func classifySessionHealthObservation(
	result *report.Envelope[sessionHealthExecution],
	field string,
	observation *session.Observation,
) {
	for _, issue := range observation.Issues {
		if issue.Code == "representation_loss" && issue.Source == "process.name" {
			addSessionHealthReportIssue(result, issue.Code, field+".process.name", issue.Message)
		}
	}

	incomplete := observation.ObservedAt.IsZero() ||
		observation.RequestedPID != result.Data.RequestedPID ||
		observation.System == nil ||
		observation.Process == nil ||
		len(observation.Issues) > 0

	if observation.Process != nil {
		p := observation.Process

		if p.PID != observation.RequestedPID ||
			p.ObservedAt.IsZero() ||
			p.Exists == nil {
			incomplete = true
		} else if *p.Exists {
			if p.ParentPID == nil ||
				p.Name == nil ||
				p.StartedAt == nil ||
				p.ElapsedMS == nil {
				incomplete = true
			}
		}
	}

	for _, activity := range observation.Activity {
		if activity.Provenance != session.ProvenanceObserved ||
			activity.ObservedAt == nil ||
			activity.ObservedAt.IsZero() ||
			activity.Exists == nil {
			incomplete = true
			continue
		}

		if *activity.Exists &&
			(activity.SizeBytes == nil ||
				activity.ModifiedAt == nil) {
			incomplete = true
		}
	}

	if incomplete {
		addSessionHealthReportIssue(
			result,
			"observation_incomplete",
			field,
			"Observation contains incomplete source information.",
		)
	}
}

func classifySessionHealthComparison(
	result *report.Envelope[sessionHealthExecution],
	comparison *session.ObservationComparison,
) {
	if comparison == nil {
		addSessionHealthReportIssue(
			result,
			"comparison_unavailable",
			"comparison",
			"Requested comparison is unavailable.",
		)

		return
	}

	if comparison.Context != session.ContextCompatible ||
		!comparison.CommonContextAsserted ||
		comparison.Provenance != session.ProvenanceDerived ||
		len(comparison.Issues) > 0 ||
		len(comparison.EarlierOnlyPaths) > 0 ||
		len(comparison.LaterOnlyPaths) > 0 {
		addSessionHealthReportIssue(
			result,
			"comparison_incomplete",
			"comparison",
			"Comparison contains incomplete context or inventory information.",
		)
	}

	if comparison.Process == nil ||
		comparison.Process.Provenance != session.ProvenanceDerived ||
		len(comparison.Process.Issues) > 0 {
		addSessionHealthReportIssue(
			result,
			"process_comparison_incomplete",
			"comparison.process",
			"Process comparison is incomplete.",
		)
	}

	for i, activity := range comparison.Activity {
		if activity.Provenance != session.ProvenanceDerived ||
			activity.MetadataChanged == nil ||
			len(activity.Issues) > 0 {
			addSessionHealthReportIssue(
				result,
				"activity_comparison_incomplete",
				fmt.Sprintf("comparison.activity[%d]", i),
				"Activity comparison is incomplete.",
			)
		}
	}
}

func sessionHealthReportExitCode(status report.Status) int {
	if status == report.StatusOK {
		return 0
	}

	return 1
}
