package main

import (
	"fmt"
	"time"

	"agentfoundry.local/agenttoolkit/internal/session"
)

type sessionHealthCollectFunc func(
	session.ObservationRequest,
) (session.Observation, error)

type sessionHealthExecution struct {
	RequestedPID int                            `json:"requested_pid"`
	IntervalMS   *int64                         `json:"interval_ms"`
	First        *session.Observation           `json:"first"`
	Second       *session.Observation           `json:"second"`
	Comparison   *session.ObservationComparison `json:"comparison"`
	Issues       []session.ObservationIssue     `json:"issues"`
}

func executeSessionHealth(
	opts sessionHealthOptions,
	collect sessionHealthCollectFunc,
	wait func(time.Duration),
) (sessionHealthExecution, error) {
	result := sessionHealthExecution{
		RequestedPID: opts.request.PID,
		Issues:       []session.ObservationIssue{},
	}

	if opts.help {
		return result, fmt.Errorf(
			"help options cannot execute observations",
		)
	}

	if collect == nil {
		return result, fmt.Errorf(
			"observation collector unavailable",
		)
	}

	if opts.interval != 0 {
		if opts.interval < time.Second ||
			opts.interval > time.Minute ||
			opts.interval%time.Second != 0 {
			return result, fmt.Errorf(
				"invalid observation interval",
			)
		}

		if wait == nil {
			return result, fmt.Errorf(
				"observation wait function unavailable",
			)
		}

		milliseconds := opts.interval.Milliseconds()
		result.IntervalMS = &milliseconds
	}

	first, err := collect(
		copySessionHealthRequest(opts.request),
	)

	if err != nil {
		appendSessionHealthExecutionIssue(
			&result,
			"first_observation_failed",
			err.Error(),
		)

		return result, nil
	}

	result.First = &first

	if opts.interval == 0 {
		return result, nil
	}

	wait(opts.interval)

	second, err := collect(
		copySessionHealthRequest(opts.request),
	)

	if err != nil {
		appendSessionHealthExecutionIssue(
			&result,
			"second_observation_failed",
			err.Error(),
		)

		return result, nil
	}

	result.Second = &second

	comparison := session.CompareObservations(
		first,
		second,
		session.ComparisonContext{
			CommonExecutionContext: true,
		},
	)

	result.Comparison = &comparison

	return result, nil
}

func copySessionHealthRequest(
	request session.ObservationRequest,
) session.ObservationRequest {
	paths := make([]string, len(request.ActivityPaths))
	copy(paths, request.ActivityPaths)

	return session.ObservationRequest{
		PID:           request.PID,
		ActivityPaths: paths,
	}
}

func appendSessionHealthExecutionIssue(
	result *sessionHealthExecution,
	code, message string,
) {
	result.Issues = append(
		result.Issues,
		session.ObservationIssue{
			Source:  "session_health_execution",
			Code:    code,
			Message: message,
		},
	)
}
