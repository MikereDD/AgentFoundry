package main

import (
	"fmt"
	"io"
	"time"

	"agentfoundry.local/agenttoolkit/internal/platform"
	"agentfoundry.local/agenttoolkit/internal/report"
	"agentfoundry.local/agenttoolkit/internal/session"
)

func runSessionHealth(
	args []string,
	stdout, stderr io.Writer,
) int {
	collector := session.ObservationCollector{
		System:   platform.CollectSystem,
		Process:  nativeProcessCollector(),
		Activity: session.FileActivityCollector{},
		Now:      time.Now,
	}

	return runSessionHealthWithDependencies(
		args,
		stdout,
		stderr,
		collector.Collect,
		time.Sleep,
		time.Now,
	)
}

func runSessionHealthWithDependencies(
	args []string,
	stdout, stderr io.Writer,
	collect sessionHealthCollectFunc,
	wait func(time.Duration),
	now func() time.Time,
) int {
	opts, err := parseSessionHealthArgs(args)

	if err != nil {
		fmt.Fprintf(
			stderr,
			"Error: %s\n",
			safeProcessText(err.Error()),
		)
		return 2
	}

	if opts.help {
		if err := writeSessionHealthHelp(stdout); err != nil {
			return sessionHealthOutputFailure(stderr, err)
		}

		return 0
	}

	if now == nil {
		fmt.Fprintln(
			stderr,
			"Error: report generation clock unavailable",
		)
		return 1
	}

	execution, executionErr := executeSessionHealth(
		opts, collect, wait,
	)

	result := buildSessionHealthReport(
		execution,
		executionErr,
		now(),
	)

	if opts.jsonOutput {
		err = report.WriteJSON(stdout, result)
	} else {
		err = writeSessionHealthText(stdout, result)
	}

	if err != nil {
		return sessionHealthOutputFailure(stderr, err)
	}

	return sessionHealthReportExitCode(result.Status)
}

func sessionHealthOutputFailure(
	stderr io.Writer,
	err error,
) int {
	fmt.Fprintf(
		stderr,
		"Error: report output failed: %s\n",
		safeProcessText(err.Error()),
	)

	return 1
}

func writeSessionHealthHelp(w io.Writer) error {
	_, err := fmt.Fprintln(w,
		"Usage: atk session-health --pid <pid> "+
			"[--activity-path <path> ...] "+
			"[--interval <seconds>s] [--json]\n"+
			"\n"+
			"Collect read-only session observations.\n"+
			"\n"+
			"Options:\n"+
			"  --pid            Process ID (1-2147483647).\n"+
			"  --activity-path  File metadata path; repeatable.\n"+
			"  --interval       Whole seconds from 1s to 60s.\n"+
			"                   Collect exactly two observations.\n"+
			"  --json           Emit structured JSON.\n"+
			"  --help, -h       Show this help; use alone.\n"+
			"\n"+
			"Without an interval, collect one observation.\n"+
			"The interval is a wait between observations,\n"+
			"not a total execution timeout.\n"+
			"\n"+
			"Exit codes:\n"+
			"  0  Requested observations obtained.\n"+
			"  1  Incomplete observation or execution/output failure.\n"+
			"  2  Invalid arguments.\n"+
			"\n"+
			"Report status describes observation completeness,\n"+
			"not agent health, productivity, or task success.",
	)

	return err
}
