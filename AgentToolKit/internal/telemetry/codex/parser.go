package codex

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"time"

	"agentfoundry.local/agenttoolkit/internal/telemetry"
)

const (
	sourceName = "codex.session.token_count"

	// Bound parser input independently of compressed file size.
	MaxRecordBytes = 8 * 1024 * 1024
	MaxInputBytes  = 256 * 1024 * 1024
)

var (
	ErrNoTelemetry = errors.New("no token telemetry records")
	ErrInputLimit  = errors.New("telemetry input limit exceeded")
	ErrInvalidData = errors.New("invalid telemetry data")
)

type record struct {
	Timestamp string          `json:"timestamp"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
}

type eventHeader struct {
	Type string `json:"type"`
}

type tokenEvent struct {
	Type       string      `json:"type"`
	Info       *tokenInfo  `json:"info"`
	RateLimits *rateLimits `json:"rate_limits"`
}

type tokenInfo struct {
	Total    *tokenUsage `json:"total_token_usage"`
	Last     *tokenUsage `json:"last_token_usage"`
	Capacity *int64      `json:"model_context_window"`
}

type tokenUsage struct {
	Input  *int64 `json:"input_tokens"`
	Cached *int64 `json:"cached_input_tokens"`
	Output *int64 `json:"output_tokens"`
	Total  *int64 `json:"total_tokens"`
}

type rateLimits struct {
	Primary   *quotaWindow `json:"primary"`
	Secondary *quotaWindow `json:"secondary"`
}

type quotaWindow struct {
	UsedPercent   *float64 `json:"used_percent"`
	WindowMinutes *int64   `json:"window_minutes"`
	ResetsAt      *int64   `json:"resets_at"`
}

func observed[T any](
	value *T,
	at time.Time,
	source string,
) telemetry.Measurement[T] {
	if value == nil {
		return telemetry.Unavailable[T](source)
	}

	copied := *value

	return telemetry.Measurement[T]{
		Value:      &copied,
		Provenance: telemetry.ProvenanceObserved,
		Source:     source,
		ObservedAt: &at,
	}
}

func derived[T any](
	value T,
	at time.Time,
	source string,
	basis string,
) telemetry.Measurement[T] {
	return telemetry.Measurement[T]{
		Value:      &value,
		Provenance: telemetry.ProvenanceDerived,
		Source:     source,
		ObservedAt: &at,
		Basis:      basis,
	}
}

func mapUsage(
	usage *tokenUsage,
	at time.Time,
	source string,
) telemetry.TokenConsumption {
	return telemetry.TokenConsumption{
		Scope:         telemetry.Unavailable[telemetry.ConsumptionScope](source),
		ScopeID:       telemetry.Unavailable[string](source),
		Input:         observed(usage.Input, at, source+".input_tokens"),
		CachedInput:   observed(usage.Cached, at, source+".cached_input_tokens"),
		UncachedInput: telemetry.Unavailable[int64](source),
		Output:        observed(usage.Output, at, source+".output_tokens"),
		Total:         observed(usage.Total, at, source+".total_tokens"),
	}
}

func mapQuota(
	window *quotaWindow,
	at time.Time,
	name string,
) (telemetry.QuotaWindow, error) {
	source := sourceName + ".rate_limits." + name

	q := telemetry.QuotaWindow{
		ID:              derived(name, at, source, "source window field name"),
		Kind:            telemetry.Unavailable[telemetry.QuotaWindowKind](source),
		Unit:            telemetry.Unavailable[string](source),
		Remaining:       telemetry.Unavailable[float64](source),
		Limit:           telemetry.Unavailable[float64](source),
		RemainingPct:    telemetry.Unavailable[float64](source),
		DurationSeconds: telemetry.Unavailable[int64](source),
		ResetsAt:        telemetry.Unavailable[time.Time](source),
	}

	if window.UsedPercent != nil {
		used := *window.UsedPercent

		if math.IsNaN(used) || math.IsInf(used, 0) ||
			used < 0 || used > 100 {
			return q, ErrInvalidData
		}

		q.RemainingPct = derived(
			100-used, at, source+".used_percent",
			"100 minus reported used percentage",
		)
	}

	if window.WindowMinutes != nil {
		minutes := *window.WindowMinutes

		if minutes <= 0 || minutes > math.MaxInt64/60 {
			return q, ErrInvalidData
		}

		q.DurationSeconds = derived(
			minutes*60, at, source+".window_minutes",
			"reported minutes multiplied by 60",
		)
	}

	if window.ResetsAt != nil {
		seconds := *window.ResetsAt

		// Restrict converted timestamps to JSON-compatible years.
		if seconds < 0 || seconds > 253402300799 {
			return q, ErrInvalidData
		}

		q.ResetsAt = derived(
			time.Unix(seconds, 0).UTC(),
			at,
			source+".resets_at",
			"Unix seconds converted to UTC",
		)
	}

	return q, nil
}

func mapEvent(
	event tokenEvent,
	at time.Time,
) (telemetry.Observation, error) {
	o := telemetry.NewObservation(at)

	if event.Info != nil {
		info := event.Info

		o.Context.CapacityTokens = observed(
			info.Capacity, at,
			sourceName+".info.model_context_window",
		)

		if info.Total != nil {
			o.Tokens = append(o.Tokens, mapUsage(
				info.Total, at,
				sourceName+".info.total_token_usage",
			))
		}

		if info.Last != nil {
			o.Tokens = append(o.Tokens, mapUsage(
				info.Last, at,
				sourceName+".info.last_token_usage",
			))
		}
	}

	if event.RateLimits != nil {
		windows := []struct {
			name   string
			window *quotaWindow
		}{
			{"primary", event.RateLimits.Primary},
			{"secondary", event.RateLimits.Secondary},
		}

		for _, entry := range windows {
			if entry.window == nil {
				continue
			}

			q, err := mapQuota(entry.window, at, entry.name)

			if err != nil {
				return telemetry.Observation{}, err
			}

			o.Quotas = append(o.Quotas, q)
		}
	}

	if errs := telemetry.Validate(o); len(errs) != 0 {
		return telemetry.Observation{}, fmt.Errorf(
			"%w: %s (%s)",
			ErrInvalidData, errs[0].Field, errs[0].Code,
		)
	}

	return o, nil
}

// Parse reads historical Codex JSONL and returns the most recent
// token-count observation by event timestamp.
//
// Equal timestamps are resolved by source record order.
// Missing fields are not backfilled from older observations.
//
// Errors never include raw records or untrusted field values.
// Cancellation is checked between records; an arbitrary blocked
// io.Reader cannot be interrupted by this function.
func Parse(
	ctx context.Context,
	reader io.Reader,
) (telemetry.Observation, error) {
	if err := ctx.Err(); err != nil {
		return telemetry.Observation{}, err
	}

	limited := &io.LimitedReader{
		R: reader,
		N: MaxInputBytes + 1,
	}

	scanner := bufio.NewScanner(limited)
	scanner.Buffer(make([]byte, 64*1024), MaxRecordBytes)

	var latest telemetry.Observation
	found := false
	line := 0

	for scanner.Scan() {
		line++

		if err := ctx.Err(); err != nil {
			return telemetry.Observation{}, err
		}

		if len(scanner.Bytes()) == 0 {
			continue
		}

		var r record

		if err := json.Unmarshal(scanner.Bytes(), &r); err != nil {
			return telemetry.Observation{}, fmt.Errorf(
				"%w: record %d", ErrInvalidData, line,
			)
		}

		if r.Type != "event_msg" {
			continue
		}

		var header eventHeader

		if err := json.Unmarshal(r.Payload, &header); err != nil {
			return telemetry.Observation{}, fmt.Errorf(
				"%w: event record %d", ErrInvalidData, line,
			)
		}

		if header.Type != "token_count" {
			continue
		}

		at, err := time.Parse(time.RFC3339Nano, r.Timestamp)

		if err != nil || at.IsZero() {
			return telemetry.Observation{}, fmt.Errorf(
				"%w: timestamp at record %d", ErrInvalidData, line,
			)
		}

		var event tokenEvent

		if err := json.Unmarshal(r.Payload, &event); err != nil {
			return telemetry.Observation{}, fmt.Errorf(
				"%w: token record %d", ErrInvalidData, line,
			)
		}

		observation, err := mapEvent(event, at.UTC())

		if err != nil {
			return telemetry.Observation{}, fmt.Errorf(
				"%w: token record %d", err, line,
			)
		}

		if !found || !observation.ObservedAt.Before(latest.ObservedAt) {
			latest = observation
			found = true
		}
	}

	if err := ctx.Err(); err != nil {
		return telemetry.Observation{}, err
	}

	if limited.N == 0 {
		return telemetry.Observation{}, ErrInputLimit
	}

	if scanner.Err() != nil {
		return telemetry.Observation{}, errors.New(
			"telemetry read failed or record size limit exceeded",
		)
	}

	if !found {
		return telemetry.Observation{}, ErrNoTelemetry
	}

	return latest, nil
}
