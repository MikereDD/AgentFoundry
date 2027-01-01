package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"agentfoundry.local/agenttoolkit/internal/report"
	"agentfoundry.local/agenttoolkit/internal/telemetry"
	"agentfoundry.local/agenttoolkit/internal/telemetry/codex"
)

type telemetryOptions struct {
	request    telemetry.CollectionRequest
	jsonOutput bool
	help       bool
}

type telemetryPayload struct {
	Adapter     telemetry.AdapterDescriptor `json:"adapter"`
	Observation *telemetry.Observation      `json:"observation"`
}

func parseTelemetryArgs(args []string) (telemetryOptions, error) {
	var opts telemetryOptions

	if len(args) == 1 &&
		(args[0] == "--help" || args[0] == "-h") {
		opts.help = true
		return opts, nil
	}

	seenAdapter := false
	seenSource := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--adapter":
			if seenAdapter || i+1 >= len(args) {
				return opts, errors.New("invalid or duplicate --adapter")
			}
			i++
			opts.request.AdapterID = args[i]
			seenAdapter = true

		case "--source":
			if seenSource || i+1 >= len(args) {
				return opts, errors.New("invalid or duplicate --source")
			}
			i++
			opts.request.Target = args[i]
			seenSource = true

		case "--json":
			if opts.jsonOutput {
				return opts, errors.New("duplicate --json")
			}
			opts.jsonOutput = true

		default:
			return opts, errors.New("invalid telemetry arguments")
		}
	}

	if !seenAdapter || !seenSource {
		return opts, errors.New("--adapter and --source are required")
	}

	if opts.request.AdapterID != codex.AdapterID {
		return opts, errors.New("unsupported telemetry adapter")
	}

	target := opts.request.Target

	if !utf8.ValidString(target) {
		return opts, errors.New("telemetry source must be valid UTF-8")
	}

	if strings.TrimSpace(target) == "" ||
		strings.ContainsRune(target, '\x00') ||
		strings.HasPrefix(target, "-") {
		return opts, errors.New("invalid telemetry source")
	}

	return opts, nil
}

func runTelemetry(args []string, stdout, stderr io.Writer) int {
	return runTelemetryWithDependencies(
		args, stdout, stderr, codex.Adapter{}, time.Now,
	)
}

func runTelemetryWithDependencies(
	args []string,
	stdout, stderr io.Writer,
	adapter telemetry.Adapter,
	now func() time.Time,
) int {
	opts, err := parseTelemetryArgs(args)

	if err != nil {
		fmt.Fprintf(stderr, "Error: %s\n", err.Error())
		return 2
	}

	if opts.help {
		if err := writeTelemetryHelp(stdout); err != nil {
			return telemetryOutputFailure(stderr)
		}
		return 0
	}

	if adapter == nil || now == nil {
		fmt.Fprintln(stderr, "Error: telemetry dependencies unavailable")
		return 1
	}

	descriptor := adapter.Descriptor()

	if len(telemetry.ValidateDescriptor(descriptor)) != 0 ||
		len(telemetry.ValidateRequest(opts.request, descriptor)) != 0 {
		fmt.Fprintln(stderr, "Error: invalid telemetry adapter configuration")
		return 1
	}

	observation, collectionErr := adapter.Collect(
		context.Background(), opts.request,
	)

	result := buildTelemetryReport(
		descriptor, observation, collectionErr, now(),
	)

	if opts.jsonOutput {
		err = report.WriteJSON(stdout, result)
	} else {
		err = report.WriteText(stdout, result, renderTelemetryPayload)
	}

	if err != nil {
		return telemetryOutputFailure(stderr)
	}

	if result.Status != report.StatusOK {
		return 1
	}

	return 0
}

func buildTelemetryReport(
	descriptor telemetry.AdapterDescriptor,
	observation telemetry.Observation,
	collectionErr error,
	generatedAt time.Time,
) report.Envelope[telemetryPayload] {
	result := report.New(
		"telemetry", version, generatedAt,
		telemetryPayload{Adapter: descriptor},
	)

	if collectionErr != nil {
		result.Status = report.StatusError
		result.Issues = append(result.Issues, report.Issue{
			Code:    "collection_failed",
			Message: telemetryCollectionMessage(collectionErr),
		})
		return result
	}

	if len(telemetry.Validate(observation)) != 0 {
		result.Status = report.StatusError
		result.Issues = append(result.Issues, report.Issue{
			Code:    "invalid_observation",
			Message: "Adapter returned an invalid observation.",
		})
		return result
	}

	result.Data.Observation = &observation

	if len(observation.Issues) != 0 {
		result.Status = report.StatusPartial
		result.Issues = append(result.Issues, report.Issue{
			Code:    "observation_incomplete",
			Message: "Observation contains source-specific issues.",
		})
	}

	if generatedAt.IsZero() {
		result.Status = report.StatusPartial
		result.Issues = append(result.Issues, report.Issue{
			Code:    "report_timestamp_unavailable",
			Message: "Report generation timestamp is unavailable.",
		})
	}

	return result
}

func telemetryCollectionMessage(err error) string {
	switch {
	case errors.Is(err, codex.ErrUnsupportedSource):
		return "Unsupported telemetry source."
	case errors.Is(err, codex.ErrSourceOpen):
		return "Unable to open telemetry source."
	case errors.Is(err, codex.ErrSourceLimit),
		errors.Is(err, codex.ErrInputLimit):
		return "Telemetry source or input limit exceeded."
	case errors.Is(err, codex.ErrSourceChanged):
		return "Telemetry source changed during collection."
	case errors.Is(err, codex.ErrDecoder):
		return "Unable to initialize telemetry decoder."
	case errors.Is(err, codex.ErrNoTelemetry):
		return "No telemetry records found."
	case errors.Is(err, codex.ErrInvalidData):
		return "Invalid telemetry data."
	case errors.Is(err, context.Canceled):
		return "Telemetry collection cancelled."
	case errors.Is(err, context.DeadlineExceeded):
		return "Telemetry collection deadline exceeded."
	default:
		return "Telemetry collection failed."
	}
}

func telemetryOutputFailure(stderr io.Writer) int {
	fmt.Fprintln(stderr, "Error: telemetry report output failed")
	return 1
}

func writeTelemetryHelp(w io.Writer) error {
	_, err := fmt.Fprintln(w,
		"Usage: atk telemetry --adapter <id> --source <path> [--json]\n"+
			"\n"+
			"Collect read-only historical telemetry.\n"+
			"\n"+
			"Options:\n"+
			"  --adapter    Explicit adapter ID: codex.\n"+
			"  --source     Local JSONL or JSONL.ZST file.\n"+
			"  --json       Emit structured JSON.\n"+
			"  --help, -h   Show this help; use alone.\n"+
			"\n"+
			"Exit codes:\n"+
			"  0  Observation collected successfully.\n"+
			"  1  Incomplete observation or collection/output failure.\n"+
			"  2  Invalid arguments.\n"+
			"\n"+
			"Historical telemetry does not establish current account allowance.\n"+
			"Unavailable measurements are not zero-valued measurements.",
	)
	return err
}

func renderTelemetryPayload(
	w io.Writer,
	data telemetryPayload,
) error {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "Adapter: %s %s\n",
		safeProcessText(data.Adapter.ID),
		safeProcessText(data.Adapter.Version),
	)

	o := data.Observation

	if o == nil {
		fmt.Fprintln(&buf, "Observation: unavailable")
	} else {
		fmt.Fprintf(&buf, "Historical observation: %s\n",
			o.ObservedAt.UTC().Format(time.RFC3339Nano),
		)

		fmt.Fprintln(&buf, "\nContext:")
		renderTelemetryMeasurement(&buf, "Capacity tokens", o.Context.CapacityTokens)
		renderTelemetryMeasurement(&buf, "Occupied tokens", o.Context.OccupiedTokens)
		renderTelemetryMeasurement(&buf, "Occupancy percentage", o.Context.Percentage)

		fmt.Fprintln(&buf, "\nIdentity:")
		renderTelemetryMeasurement(&buf, "Host", o.Identity.Host)
		renderTelemetryMeasurement(&buf, "Provider", o.Identity.Provider)
		renderTelemetryMeasurement(&buf, "Model", o.Identity.Model)
		renderTelemetryMeasurement(&buf, "Session ID", o.Identity.SessionID)

		fmt.Fprintln(&buf, "\nReasoning:")
		renderTelemetryMeasurement(&buf, "Requested", o.Reasoning.Requested)
		renderTelemetryMeasurement(&buf, "Effective", o.Reasoning.Effective)

		fmt.Fprintln(&buf, "\nToken consumption:")

		if len(o.Tokens) == 0 {
			fmt.Fprintln(&buf, "  unavailable")
		}

		for i, usage := range o.Tokens {
			fmt.Fprintf(&buf, "  Record %d:\n", i+1)
			renderTelemetryMeasurement(&buf, "Scope", usage.Scope)
			renderTelemetryMeasurement(&buf, "Scope ID", usage.ScopeID)
			renderTelemetryMeasurement(&buf, "Input", usage.Input)
			renderTelemetryMeasurement(&buf, "Cached input", usage.CachedInput)
			renderTelemetryMeasurement(&buf, "Uncached input", usage.UncachedInput)
			renderTelemetryMeasurement(&buf, "Output", usage.Output)
			renderTelemetryMeasurement(&buf, "Total", usage.Total)
		}

		fmt.Fprintln(&buf, "\nQuota windows:")

		if len(o.Quotas) == 0 {
			fmt.Fprintln(&buf, "  unavailable")
		}

		for i, quota := range o.Quotas {
			fmt.Fprintf(&buf, "  Window %d:\n", i+1)
			renderTelemetryMeasurement(&buf, "ID", quota.ID)
			renderTelemetryMeasurement(&buf, "Kind", quota.Kind)
			renderTelemetryMeasurement(&buf, "Unit", quota.Unit)
			renderTelemetryMeasurement(&buf, "Remaining", quota.Remaining)
			renderTelemetryMeasurement(&buf, "Limit", quota.Limit)
			renderTelemetryMeasurement(&buf, "Remaining percentage", quota.RemainingPct)
			renderTelemetryMeasurement(&buf, "Duration seconds", quota.DurationSeconds)
			renderTelemetryMeasurement(&buf, "Resets at", quota.ResetsAt)
		}

		fmt.Fprintln(&buf, "\nExecution:")
		renderTelemetryMeasurement(&buf, "Activity", o.Execution.Activity)
		renderTelemetryMeasurement(&buf, "Pending approvals", o.Execution.PendingApprovals)
		renderTelemetryMeasurement(&buf, "Rate limited", o.Execution.RateLimited)
		renderTelemetryMeasurement(&buf, "Tool interrupted", o.Execution.ToolInterrupted)

		for _, issue := range o.Issues {
			fmt.Fprintf(&buf, "Source issue [%s]: %s\n",
				safeProcessText(issue.Code),
				safeProcessText(issue.Message),
			)
		}
	}

	fmt.Fprintln(&buf,
		"\nHistorical telemetry is not current account allowance.")
	fmt.Fprintln(&buf,
		"Reported measurements do not establish productivity or task completion.")

	_, err := io.Copy(w, &buf)
	return err
}

func renderTelemetryMeasurement[T any](
	w io.Writer,
	label string,
	measurement telemetry.Measurement[T],
) {
	value := "unavailable"

	if measurement.Value != nil {
		switch v := any(*measurement.Value).(type) {
		case time.Time:
			value = v.UTC().Format(time.RFC3339Nano)
		default:
			value = safeProcessText(fmt.Sprint(v))
		}
	}

	fmt.Fprintf(w, "    %s: %s [%s]\n",
		label, value, safeProcessText(string(measurement.Provenance)),
	)

	if measurement.Source != "" {
		fmt.Fprintf(w, "      Source: %s\n",
			safeProcessText(measurement.Source))
	}

	if measurement.ObservedAt != nil {
		fmt.Fprintf(w, "      Observed: %s\n",
			measurement.ObservedAt.UTC().Format(time.RFC3339Nano))
	}

	if measurement.Basis != "" {
		fmt.Fprintf(w, "      Basis: %s\n",
			safeProcessText(measurement.Basis))
	}
}
