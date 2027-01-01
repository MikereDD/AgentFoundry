package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"agentfoundry.local/agenttoolkit/internal/session"
)

type sessionHealthOptions struct {
	request    session.ObservationRequest
	interval   time.Duration
	jsonOutput bool
	help       bool
}

func parseSessionHealthArgs(
	args []string,
) (sessionHealthOptions, error) {
	var opts sessionHealthOptions

	if len(args) == 1 &&
		(args[0] == "--help" || args[0] == "-h") {
		opts.help = true
		return opts, nil
	}

	seenPID := false
	seenInterval := false
	seenPaths := make(map[string]struct{})

	opts.request.ActivityPaths = []string{}

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--pid":
			if seenPID || i+1 >= len(args) {
				return opts, fmt.Errorf(
					"invalid or duplicate --pid",
				)
			}

			i++

			pid, err := parseSessionHealthPID(args[i])

			if err != nil {
				return opts, err
			}

			opts.request.PID = pid
			seenPID = true

		case "--activity-path":
			if i+1 >= len(args) {
				return opts, fmt.Errorf(
					"--activity-path requires a value",
				)
			}

			i++
			path := args[i]

			if !utf8.ValidString(path) {
				return opts, fmt.Errorf("activity path must be valid UTF-8")
			}

			if strings.TrimSpace(path) == "" ||
				strings.ContainsRune(path, '\x00') ||
				strings.HasPrefix(path, "-") {
				return opts, fmt.Errorf(
					"invalid activity path",
				)
			}

			if _, exists := seenPaths[path]; exists {
				return opts, fmt.Errorf(
					"duplicate activity path",
				)
			}

			seenPaths[path] = struct{}{}

			opts.request.ActivityPaths = append(
				opts.request.ActivityPaths, path,
			)

		case "--interval":
			if seenInterval || i+1 >= len(args) {
				return opts, fmt.Errorf(
					"invalid or duplicate --interval",
				)
			}

			i++

			interval, err := parseSessionHealthInterval(
				args[i],
			)

			if err != nil {
				return opts, err
			}

			opts.interval = interval
			seenInterval = true

		case "--json":
			if opts.jsonOutput {
				return opts, fmt.Errorf("duplicate --json")
			}

			opts.jsonOutput = true

		default:
			return opts, fmt.Errorf(
				"invalid session-health arguments",
			)
		}
	}

	if !seenPID {
		return opts, fmt.Errorf("--pid is required")
	}

	return opts, nil
}

func parseSessionHealthPID(raw string) (int, error) {
	if !sessionHealthDecimal(raw) {
		return 0, fmt.Errorf(
			"PID must be a positive decimal integer",
		)
	}

	pid, err := strconv.ParseInt(raw, 10, 32)

	if err != nil || pid <= 0 {
		return 0, fmt.Errorf(
			"PID must be between 1 and 2147483647",
		)
	}

	return int(pid), nil
}

func parseSessionHealthInterval(
	raw string,
) (time.Duration, error) {
	const message = "interval must be whole seconds from 1s to 60s"

	if !strings.HasSuffix(raw, "s") {
		return 0, fmt.Errorf("%s", message)
	}

	seconds := strings.TrimSuffix(raw, "s")

	if !sessionHealthDecimal(seconds) {
		return 0, fmt.Errorf("%s", message)
	}

	value, err := strconv.ParseUint(seconds, 10, 8)

	if err != nil || value < 1 || value > 60 {
		return 0, fmt.Errorf("%s", message)
	}

	return time.Duration(value) * time.Second, nil
}

func sessionHealthDecimal(raw string) bool {
	if raw == "" {
		return false
	}

	for _, c := range raw {
		if c < '0' || c > '9' {
			return false
		}
	}

	return true
}
