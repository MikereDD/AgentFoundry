package main

import (
	"fmt"
	"io"
	"time"

	"agentfoundry.local/agenttoolkit/internal/platform"
	"agentfoundry.local/agenttoolkit/internal/report"
)

type systemPayload struct {
	Hostname             string `json:"hostname"`
	OS                   string `json:"os"`
	Architecture         string `json:"architecture"`
	LogicalCPUsAvailable int    `json:"logical_cpus_available"`
	GoVersion            string `json:"go_version"`
	PID                  int    `json:"pid"`
}

func runSystemProbe(args []string, stdout, stderr io.Writer) int {
	return runSystemProbeWithCollector(
		args, stdout, stderr, platform.CollectSystem,
	)
}

func runSystemProbeWithCollector(
	args []string,
	stdout, stderr io.Writer,
	collect func() (platform.SystemInfo, error),
) int {
	jsonOutput := false

	switch {
	case len(args) == 0:
	case len(args) == 1 && args[0] == "--json":
		jsonOutput = true
	case len(args) == 1 &&
		(args[0] == "--help" || args[0] == "-h"):
		_, err := fmt.Fprintln(stdout,
			"Usage: atk system-probe [--json]\n"+
				"Collect read-only system information.",
		)
		if err != nil {
			fmt.Fprintf(stderr, "Error: report output failed: %s\n", safeProcessText(err.Error()))
			return 1
		}
		return 0
	default:
		fmt.Fprintln(stderr, "Error: invalid system-probe arguments")
		return 2
	}

	info, err := collect()

	var result report.Envelope[systemPayload]

	if err != nil {
		result = report.Envelope[systemPayload]{
			SchemaVersion: report.SchemaVersion,
			Tool:          "system-probe",
			ToolVersion:   version,
			ObservedAt:    time.Now().UTC(),
			Status:        report.StatusError,
			Issues: []report.Issue{
				{
					Code:    "collection_failed",
					Message: err.Error(),
				},
			},
		}
	} else {
		result = report.New(
			"system-probe",
			version,
			info.ObservedAt,
			systemPayload{
				Hostname:             info.Hostname,
				OS:                   info.OS,
				Architecture:         info.Architecture,
				LogicalCPUsAvailable: info.LogicalCPUsAvailable,
				GoVersion:            info.GoVersion,
				PID:                  info.PID,
			},
		)
	}

	if jsonOutput {
		err = report.WriteJSON(stdout, result)
	} else {
		textResult := result
		textResult.Issues = append([]report.Issue(nil), result.Issues...)

		for i := range textResult.Issues {
			issue := &textResult.Issues[i]
			issue.Code = safeProcessText(issue.Code)
			issue.Field = safeProcessText(issue.Field)
			issue.Message = safeProcessText(issue.Message)
		}

		err = report.WriteText(stdout, textResult, renderSystemPayload)
	}

	if err != nil {
		fmt.Fprintf(stderr, "Error: report output failed: %s\n", safeProcessText(err.Error()))
		return 1
	}

	if result.Status == report.StatusError {
		return 1
	}

	return 0
}

func renderSystemPayload(w io.Writer, data systemPayload) error {
	_, err := fmt.Fprintf(w,
		"Hostname:     %s\n"+
			"OS:           %s\n"+
			"Architecture: %s\n"+
			"Logical CPUs: %d\n"+
			"Go runtime:   %s\n"+
			"PID:          %d\n",
		safeProcessText(data.Hostname),
		safeProcessText(data.OS),
		safeProcessText(data.Architecture),
		data.LogicalCPUsAvailable,
		safeProcessText(data.GoVersion),
		data.PID,
	)

	return err
}
