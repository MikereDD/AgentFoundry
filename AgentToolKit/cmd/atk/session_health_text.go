package main

import (
	"bytes"
	"fmt"
	"io"
	"time"

	"agentfoundry.local/agenttoolkit/internal/report"
	"agentfoundry.local/agenttoolkit/internal/session"
)

func writeSessionHealthText(
	w io.Writer,
	result report.Envelope[sessionHealthExecution],
) error {
	textResult := result

	textResult.Issues = append(
		[]report.Issue(nil),
		result.Issues...,
	)

	for i := range textResult.Issues {
		issue := &textResult.Issues[i]

		issue.Code = safeProcessText(issue.Code)
		issue.Field = safeProcessText(issue.Field)
		issue.Message = safeProcessText(issue.Message)
	}

	return report.WriteText(
		w,
		textResult,
		renderSessionHealthPayload,
	)
}

func renderSessionHealthPayload(
	w io.Writer,
	data sessionHealthExecution,
) error {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "Requested PID: %d\n", data.RequestedPID)

	if data.IntervalMS == nil {
		fmt.Fprintln(&buf, "Requested interval: not requested")
	} else {
		fmt.Fprintf(
			&buf,
			"Requested interval (ms): %d\n",
			*data.IntervalMS,
		)
	}

	renderHealthObservation(
		&buf,
		"First observation",
		data.First,
	)

	if data.IntervalMS != nil || data.Second != nil {
		renderHealthObservation(
			&buf,
			"Second observation",
			data.Second,
		)
	}

	if data.IntervalMS != nil || data.Comparison != nil {
		renderHealthComparison(&buf, data.Comparison)
	}

	renderHealthIssues(&buf, data.Issues)

	fmt.Fprintln(&buf)
	fmt.Fprintln(
		&buf,
		"Report status describes observation completeness, not agent health.",
	)
	fmt.Fprintln(
		&buf,
		"Process presence and activity metadata do not establish productivity,",
	)
	fmt.Fprintln(
		&buf,
		"task completion, or uninterrupted execution.",
	)

	_, err := io.Copy(w, &buf)
	return err
}

func renderHealthObservation(
	buf *bytes.Buffer,
	heading string,
	observation *session.Observation,
) {
	fmt.Fprintf(buf, "\n%s:\n", heading)

	if observation == nil {
		fmt.Fprintln(buf, "  unavailable")
		return
	}

	fmt.Fprintf(
		buf,
		"  Observed: %s\n",
		healthTextTime(&observation.ObservedAt),
	)

	fmt.Fprintf(
		buf,
		"  Requested PID: %d\n",
		observation.RequestedPID,
	)

	fmt.Fprintln(buf, "  System:")

	if observation.System == nil {
		fmt.Fprintln(buf, "    unavailable")
	} else {
		s := observation.System

		fmt.Fprintf(
			buf,
			"    Observed: %s\n"+
				"    Host: %s\n"+
				"    OS: %s\n"+
				"    Architecture: %s\n"+
				"    Logical CPUs available: %d\n"+
				"    Go runtime: %s\n"+
				"    Collector PID: %d\n",
			healthTextTime(&s.ObservedAt),
			safeProcessText(s.Hostname),
			safeProcessText(s.OS),
			safeProcessText(s.Architecture),
			s.LogicalCPUsAvailable,
			safeProcessText(s.GoVersion),
			s.PID,
		)
	}

	fmt.Fprintln(buf, "  Process:")

	if observation.Process == nil {
		fmt.Fprintln(buf, "    unavailable")
	} else {
		p := observation.Process

		fmt.Fprintf(
			buf,
			"    Observed: %s\n"+
				"    PID: %d\n"+
				"    Exists: %s\n"+
				"    Parent PID: %s\n"+
				"    Name: %s\n"+
				"    Started: %s\n"+
				"    Elapsed (ms): %s\n",
			healthTextTime(&p.ObservedAt),
			p.PID,
			healthTextValue(p.Exists),
			healthTextValue(p.ParentPID),
			healthTextValue(p.Name),
			healthTextTime(p.StartedAt),
			healthTextValue(p.ElapsedMS),
		)
	}

	fmt.Fprintln(buf, "  Activity:")

	if len(observation.Activity) == 0 {
		fmt.Fprintln(buf, "    none")
	}

	for _, activity := range observation.Activity {
		fmt.Fprintf(
			buf,
			"    Path: %s\n"+
				"      Observed: %s\n"+
				"      Provenance: %s\n"+
				"      Exists: %s\n"+
				"      Size (bytes): %s\n"+
				"      Modified: %s\n",
			safeProcessText(activity.Path),
			healthTextTime(activity.ObservedAt),
			safeProcessText(string(activity.Provenance)),
			healthTextValue(activity.Exists),
			healthTextValue(activity.SizeBytes),
			healthTextTime(activity.ModifiedAt),
		)
	}

	renderHealthIssues(buf, observation.Issues)
}

func renderHealthComparison(
	buf *bytes.Buffer,
	comparison *session.ObservationComparison,
) {
	fmt.Fprintln(buf, "\nComparison:")

	if comparison == nil {
		fmt.Fprintln(buf, "  unavailable")
		return
	}

	fmt.Fprintf(
		buf,
		"  Earlier requested PID: %d\n"+
			"  Later requested PID: %d\n"+
			"  Earlier observed: %s\n"+
			"  Later observed: %s\n"+
			"  Context: %s\n"+
			"  Common context asserted: %t\n"+
			"  Provenance: %s\n",
		comparison.EarlierRequestedPID,
		comparison.LaterRequestedPID,
		healthTextTime(comparison.EarlierObservedAt),
		healthTextTime(comparison.LaterObservedAt),
		safeProcessText(string(comparison.Context)),
		comparison.CommonContextAsserted,
		safeProcessText(string(comparison.Provenance)),
	)

	fmt.Fprintln(buf, "  Process comparison:")

	if comparison.Process == nil {
		fmt.Fprintln(buf, "    unavailable")
	} else {
		p := comparison.Process

		fmt.Fprintf(
			buf,
			"    Earlier PID: %d\n"+
				"    Later PID: %d\n"+
				"    Earlier observed: %s\n"+
				"    Later observed: %s\n"+
				"    Earlier exists: %s\n"+
				"    Later exists: %s\n"+
				"    Earlier started: %s\n"+
				"    Later started: %s\n"+
				"    Provenance: %s\n"+
				"    State: %s\n"+
				"    Identity matched: %s\n",
			p.EarlierPID,
			p.LaterPID,
			healthTextTime(p.EarlierObservedAt),
			healthTextTime(p.LaterObservedAt),
			healthTextValue(p.EarlierExists),
			healthTextValue(p.LaterExists),
			healthTextTime(p.EarlierStartedAt),
			healthTextTime(p.LaterStartedAt),
			safeProcessText(string(p.Provenance)),
			safeProcessText(string(p.State)),
			healthTextValue(p.IdentityMatched),
		)

		renderHealthIssues(buf, p.Issues)
	}

	fmt.Fprintln(buf, "  Activity comparisons:")

	if len(comparison.Activity) == 0 {
		fmt.Fprintln(buf, "    none")
	}

	for _, activity := range comparison.Activity {
		fmt.Fprintf(
			buf,
			"    Path: %s\n"+
				"      Earlier observed: %s\n"+
				"      Later observed: %s\n"+
				"      Provenance: %s\n"+
				"      State: %s\n"+
				"      Size delta (bytes): %s\n"+
				"      Modification timestamp changed: %s\n"+
				"      Metadata changed: %s\n",
			safeProcessText(activity.Path),
			healthTextTime(activity.EarlierObservedAt),
			healthTextTime(activity.LaterObservedAt),
			safeProcessText(string(activity.Provenance)),
			safeProcessText(string(activity.State)),
			healthTextValue(activity.SizeDeltaBytes),
			healthTextValue(activity.ModifiedAtChanged),
			healthTextValue(activity.MetadataChanged),
		)

		renderHealthIssues(buf, activity.Issues)
	}

	for _, path := range comparison.EarlierOnlyPaths {
		fmt.Fprintf(
			buf,
			"  Earlier-only path: %s\n",
			safeProcessText(path),
		)
	}

	for _, path := range comparison.LaterOnlyPaths {
		fmt.Fprintf(
			buf,
			"  Later-only path: %s\n",
			safeProcessText(path),
		)
	}

	renderHealthIssues(buf, comparison.Issues)
}

func renderHealthIssues(
	buf *bytes.Buffer,
	issues []session.ObservationIssue,
) {
	if len(issues) == 0 {
		return
	}

	fmt.Fprintln(buf, "  Source issues:")

	for _, issue := range issues {
		fmt.Fprintf(
			buf,
			"    [%s] %s: %s\n",
			safeProcessText(issue.Code),
			safeProcessText(issue.Source),
			safeProcessText(issue.Message),
		)
	}
}

func healthTextValue[T any](value *T) string {
	if value == nil {
		return "unavailable"
	}

	return safeProcessText(fmt.Sprint(*value))
}

func healthTextTime(value *time.Time) string {
	if value == nil || value.IsZero() {
		return "unavailable"
	}

	return value.UTC().Format(time.RFC3339Nano)
}
