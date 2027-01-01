package main

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"

	"agentfoundry.local/agenttoolkit/internal/platform"
	"agentfoundry.local/agenttoolkit/internal/report"
)

type processPayload struct {
	PID       int        `json:"pid"`
	Exists    *bool      `json:"exists"`
	ParentPID *int       `json:"parent_pid"`
	Name      *string    `json:"name"`
	StartedAt *time.Time `json:"started_at"`
	ElapsedMS *int64     `json:"elapsed_ms"`
}

type processProbeOptions struct {
	pid        int
	jsonOutput bool
	help       bool
}

func parseProcessProbeArgs(args []string) (processProbeOptions, error) {
	var opts processProbeOptions

	if len(args) == 1 &&
		(args[0] == "--help" || args[0] == "-h") {
		opts.help = true
		return opts, nil
	}

	seenPID := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--pid":
			if seenPID || i+1 >= len(args) {
				return opts, fmt.Errorf("invalid or duplicate --pid")
			}

			i++
			raw := args[i]

			if raw == "" {
				return opts, fmt.Errorf("PID is required")
			}

			for _, c := range raw {
				if c < '0' || c > '9' {
					return opts, fmt.Errorf("PID must be a positive decimal integer")
				}
			}

			pid, err := strconv.ParseInt(raw, 10, 32)

			if err != nil || pid <= 0 {
				return opts, fmt.Errorf("PID must be between 1 and 2147483647")
			}

			opts.pid = int(pid)
			seenPID = true

		case "--json":
			if opts.jsonOutput {
				return opts, fmt.Errorf("duplicate --json")
			}

			opts.jsonOutput = true

		default:
			return opts, fmt.Errorf("invalid process-probe arguments")
		}
	}

	if !seenPID {
		return opts, fmt.Errorf("--pid is required")
	}

	return opts, nil
}

func runProcessProbe(args []string, stdout, stderr io.Writer) int {
	return runProcessProbeWithCollector(
		args, stdout, stderr, nativeProcessCollector(),
	)
}

func runProcessProbeWithCollector(
	args []string,
	stdout, stderr io.Writer,
	collector platform.ProcessCollector,
) int {
	opts, err := parseProcessProbeArgs(args)

	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 2
	}

	if opts.help {
		_, err := fmt.Fprintln(stdout,
			"Usage: atk process-probe --pid <pid> [--json]\n"+
				"Collect read-only process information.",
		)

		if err != nil {
			fmt.Fprintf(stderr, "Error: report output failed: %s\n", safeProcessText(err.Error()))
			return 1
		}

		return 0
	}

	info, collectionErr := collector.CollectProcess(opts.pid)

	result := buildProcessReport(opts.pid, info, collectionErr)

	if opts.jsonOutput {
		err = report.WriteJSON(stdout, result)
	} else {
		textResult := result
		textResult.Issues = append([]report.Issue(nil), result.Issues...)

		for i := range textResult.Issues {
			textResult.Issues[i].Message =
				safeProcessText(textResult.Issues[i].Message)
		}

		err = report.WriteText(stdout, textResult, renderProcessPayload)
	}

	if err != nil {
		fmt.Fprintf(stderr, "Error: report output failed: %s\n",
			safeProcessText(err.Error()))
		return 1
	}

	if result.Status != report.StatusOK {
		return 1
	}

	return 0
}

func buildProcessReport(
	pid int,
	info platform.ProcessInfo,
	collectionErr error,
) report.Envelope[processPayload] {
	info, nameErr := platform.RepresentProcessName(info)
	collectionErr = errors.Join(collectionErr, nameErr)
	observed := info.ObservedAt

	timestampUnavailable := observed.IsZero()
	if timestampUnavailable {
		observed = time.Now().UTC()
	}

	result := report.New(
		"process-probe",
		version,
		observed,
		processPayload{PID: pid},
	)

	addIssue := func(code, message string) {
		result.Issues = append(result.Issues, report.Issue{
			Code:    code,
			Message: message,
		})
	}

	if info.PID != pid {
		result.Status = report.StatusError
		addIssue("identity_mismatch", "Collector returned an unexpected PID")

	} else if info.Exists == nil {
		result.Status = report.StatusError

		if collectionErr == nil {
			addIssue("collection_failed", "Process existence is unavailable")
		}

	} else {
		result.Data.Exists = info.Exists

		if *info.Exists {
			result.Data.ParentPID = info.ParentPID
			result.Data.Name = info.Name
			result.Data.ElapsedMS = info.ElapsedMS

			if info.StartedAt != nil {
				started := info.StartedAt.UTC()
				result.Data.StartedAt = &started
			}

			missing := []struct {
				field       string
				unavailable bool
			}{
				{"parent_pid", info.ParentPID == nil},
				{"name", info.Name == nil},
				{"started_at", info.StartedAt == nil},
				{"elapsed_ms", info.ElapsedMS == nil},
			}

			for _, item := range missing {
				if item.unavailable {
					result.Status = report.StatusPartial
					result.Issues = append(result.Issues, report.Issue{
						Code:    "unavailable",
						Field:   item.field,
						Message: "Observation unavailable",
					})
				}
			}
		}
	}

	if errors.Is(collectionErr, platform.ErrProcessNameRepresentation) {
		if result.Status == report.StatusOK {
			result.Status = report.StatusPartial
		}
		result.Issues = append(result.Issues, report.Issue{
			Code:    "representation_loss",
			Field:   "name",
			Message: platform.ErrProcessNameRepresentation.Error(),
		})
	}

	if collectionErr != nil {
		if result.Status == report.StatusError {
			addIssue("collection_failed", collectionErr.Error())
		} else {
			result.Status = report.StatusPartial
			addIssue("collection_incomplete", collectionErr.Error())
		}
	}

	if timestampUnavailable {
		if result.Status == report.StatusOK {
			result.Status = report.StatusPartial
		}

		result.Issues = append(result.Issues, report.Issue{
			Code:    "observation_timestamp_unavailable",
			Field:   "observed_at",
			Message: "Collector observation timestamp unavailable; report-generation time substituted",
		})
	}

	return result
}

func safeProcessText(value string) string {
	var out strings.Builder

	for _, c := range value {
		if unicode.IsControl(c) ||
			unicode.Is(unicode.Cf, c) ||
			c == '\u2028' || c == '\u2029' ||
			c == '\\' {
			escaped := strconv.QuoteRuneToASCII(c)
			out.WriteString(escaped[1 : len(escaped)-1])
		} else {
			out.WriteRune(c)
		}
	}

	return out.String()
}

func renderProcessPayload(w io.Writer, data processPayload) error {
	exists := "unavailable"
	parent := "unavailable"
	name := "unavailable"
	started := "unavailable"
	elapsed := "unavailable"

	if data.Exists != nil {
		exists = strconv.FormatBool(*data.Exists)
	}

	if data.ParentPID != nil {
		parent = strconv.Itoa(*data.ParentPID)
	}

	if data.Name != nil {
		name = safeProcessText(*data.Name)
	}

	if data.StartedAt != nil {
		started = data.StartedAt.UTC().Format(time.RFC3339Nano)
	}

	if data.ElapsedMS != nil {
		elapsed = strconv.FormatInt(*data.ElapsedMS, 10)
	}

	_, err := fmt.Fprintf(w,
		"PID:          %d\n"+
			"Exists:       %s\n"+
			"Parent PID:   %s\n"+
			"Name:         %s\n"+
			"Started:      %s\n"+
			"Elapsed (ms): %s\n",
		data.PID,
		exists,
		parent,
		name,
		started,
		elapsed,
	)

	return err
}
