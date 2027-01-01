package codex

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/telemetry"
)

const sample = `{"timestamp":"2026-12-01T12:00:00Z","type":"event_msg","payload":{"type":"token_count","info":{"model_context_window":100000,"total_token_usage":{"input_tokens":1000,"cached_input_tokens":800,"output_tokens":100,"reasoning_output_tokens":30,"total_tokens":1100},"last_token_usage":{"input_tokens":200,"cached_input_tokens":150,"output_tokens":20,"total_tokens":220}},"rate_limits":{"primary":{"used_percent":40,"window_minutes":300,"resets_at":1796144400},"secondary":{"used_percent":25,"window_minutes":10080}}}}`

func parseText(s string) (telemetry.Observation, error) {
	return Parse(context.Background(), strings.NewReader(s))
}

func assertValue[T comparable](
	t *testing.T,
	m telemetry.Measurement[T],
	want T,
	provenance telemetry.Provenance,
) {
	t.Helper()

	if m.Value == nil || *m.Value != want ||
		m.Provenance != provenance ||
		m.ObservedAt == nil || m.Source == "" {
		t.Fatalf("unexpected measurement: %+v", m)
	}
}

func assertUnavailable[T any](
	t *testing.T,
	m telemetry.Measurement[T],
) {
	t.Helper()

	if m.Value != nil ||
		m.Provenance != telemetry.ProvenanceUnavailable {
		t.Fatalf("expected unavailable: %+v", m)
	}
}

func TestParseComplete(t *testing.T) {
	o, err := parseText(sample)

	if err != nil {
		t.Fatal(err)
	}

	if errs := telemetry.Validate(o); len(errs) != 0 {
		t.Fatal(errs)
	}

	if len(o.Tokens) != 2 || len(o.Quotas) != 2 {
		t.Fatal("incorrect collection sizes")
	}

	assertValue(t, o.Context.CapacityTokens,
		int64(100000), telemetry.ProvenanceObserved)

	assertValue(t, o.Tokens[0].Input,
		int64(1000), telemetry.ProvenanceObserved)

	assertValue(t, o.Tokens[0].CachedInput,
		int64(800), telemetry.ProvenanceObserved)

	assertValue(t, o.Tokens[0].Output,
		int64(100), telemetry.ProvenanceObserved)

	assertValue(t, o.Tokens[0].Total,
		int64(1100), telemetry.ProvenanceObserved)

	assertValue(t, o.Tokens[1].Total,
		int64(220), telemetry.ProvenanceObserved)

	assertUnavailable(t, o.Tokens[0].UncachedInput)
	assertUnavailable(t, o.Tokens[0].Scope)
	assertUnavailable(t, o.Context.OccupiedTokens)
	assertUnavailable(t, o.Context.Percentage)

	assertValue(t, o.Quotas[0].RemainingPct,
		float64(60), telemetry.ProvenanceDerived)

	assertValue(t, o.Quotas[0].DurationSeconds,
		int64(18000), telemetry.ProvenanceDerived)

	assertValue(t, o.Quotas[1].RemainingPct,
		float64(75), telemetry.ProvenanceDerived)

	assertValue(t, o.Quotas[1].DurationSeconds,
		int64(604800), telemetry.ProvenanceDerived)

	assertValue(t, o.Quotas[0].ResetsAt,
		time.Unix(1796144400, 0).UTC(),
		telemetry.ProvenanceDerived)

	assertUnavailable(t, o.Quotas[1].ResetsAt)
	assertUnavailable(t, o.Quotas[0].Kind)
	assertUnavailable(t, o.Quotas[0].Limit)
	assertUnavailable(t, o.Identity.Model)
	assertUnavailable(t, o.Execution.RateLimited)
}

func TestLatestTimestampWins(t *testing.T) {
	newer := strings.ReplaceAll(
		sample, "12:00:00Z", "12:01:00Z",
	)

	newer = strings.ReplaceAll(
		newer, `"total_tokens":1100`, `"total_tokens":2200`,
	)

	o, err := parseText(newer + "\n" + sample)

	if err != nil {
		t.Fatal(err)
	}

	assertValue(t, o.Tokens[0].Total,
		int64(2200), telemetry.ProvenanceObserved)
}

func TestEqualTimestampLastRecordWins(t *testing.T) {
	second := strings.ReplaceAll(
		sample, `"total_tokens":1100`, `"total_tokens":3300`,
	)

	o, err := parseText(sample + "\n" + second)

	if err != nil {
		t.Fatal(err)
	}

	assertValue(t, o.Tokens[0].Total,
		int64(3300), telemetry.ProvenanceObserved)
}

func TestMissingFieldsNotBackfilled(t *testing.T) {
	later := `{"timestamp":"2026-12-01T12:02:00Z","type":"event_msg","payload":{"type":"token_count"}}`

	o, err := parseText(sample + "\n" + later)

	if err != nil {
		t.Fatal(err)
	}

	assertUnavailable(t, o.Context.CapacityTokens)

	if len(o.Tokens) != 0 || len(o.Quotas) != 0 {
		t.Fatal("historical measurements incorrectly backfilled")
	}
}

func TestZeroIsNotUnavailable(t *testing.T) {
	s := strings.ReplaceAll(
		sample, `"used_percent":40`, `"used_percent":100`,
	)

	s = strings.ReplaceAll(
		s, `"cached_input_tokens":800`, `"cached_input_tokens":0`,
	)

	o, err := parseText(s)

	if err != nil {
		t.Fatal(err)
	}

	assertValue(t, o.Quotas[0].RemainingPct,
		float64(0), telemetry.ProvenanceDerived)

	assertValue(t, o.Tokens[0].CachedInput,
		int64(0), telemetry.ProvenanceObserved)
}

func TestUnrelatedRecordsExcluded(t *testing.T) {
	unrelated := `{"type":"response_item","payload":{"text":"PRIVATE_SENTINEL"}}`
	unrelatedEvent := `{"type":"event_msg","payload":{"type":"user_message","message":"PRIVATE_SENTINEL"}}`

	o, err := parseText(
		unrelated + "\n" + unrelatedEvent + "\n\n" + sample,
	)

	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(o)

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(data), "PRIVATE_SENTINEL") {
		t.Fatal("unrelated content escaped into telemetry")
	}
}

func TestNoTelemetry(t *testing.T) {
	for _, s := range []string{
		"",
		`{"type":"session_meta","payload":{}}`,
		`{"type":"event_msg","payload":{"type":"user_message"}}`,
	} {
		_, err := parseText(s)

		if !errors.Is(err, ErrNoTelemetry) {
			t.Fatalf("expected no telemetry; got %v", err)
		}
	}
}

func TestInvalidData(t *testing.T) {
	cases := []struct {
		name string
		old  string
		new  string
	}{
		{"negative input", `"input_tokens":1000`, `"input_tokens":-1`},
		{"negative capacity", `"model_context_window":100000`, `"model_context_window":-1`},
		{"invalid percentage", `"used_percent":40`, `"used_percent":101`},
		{"negative percentage", `"used_percent":40`, `"used_percent":-1`},
		{"zero duration", `"window_minutes":300`, `"window_minutes":0`},
		{"duration overflow", `"window_minutes":300`, `"window_minutes":9223372036854775807`},
		{"invalid reset", `"resets_at":1796144400`, `"resets_at":-1`},
		{"reset overflow", `"resets_at":1796144400`, `"resets_at":9223372036854775807`},
		{"wrong type", `"input_tokens":1000`, `"input_tokens":"PRIVATE_SENTINEL"`},
		{"invalid timestamp", "2026-12-01T12:00:00Z", "PRIVATE_SENTINEL"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := strings.ReplaceAll(sample, tc.old, tc.new)
			_, err := parseText(s)

			if !errors.Is(err, ErrInvalidData) {
				t.Fatalf("expected invalid data; got %v", err)
			}

			if strings.Contains(err.Error(), "PRIVATE_SENTINEL") {
				t.Fatal("error exposed source content")
			}
		})
	}
}

func TestMalformedRecord(t *testing.T) {
	_, err := parseText(sample + "\n{PRIVATE_SENTINEL")

	if !errors.Is(err, ErrInvalidData) {
		t.Fatalf("expected invalid data; got %v", err)
	}

	if strings.Contains(err.Error(), "PRIVATE_SENTINEL") {
		t.Fatal("error exposed source content")
	}
}

func TestMalformedEvent(t *testing.T) {
	_, err := parseText(`{"type":"event_msg","payload":42}`)

	if !errors.Is(err, ErrInvalidData) {
		t.Fatalf("expected invalid data; got %v", err)
	}
}

func TestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := Parse(ctx, strings.NewReader(sample))

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation; got %v", err)
	}
}

func TestOversizedRecord(t *testing.T) {
	_, err := parseText(strings.Repeat("x", MaxRecordBytes+1))

	if err == nil {
		t.Fatal("oversized record accepted")
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("PRIVATE_SENTINEL")
}

func TestReaderFailureSanitized(t *testing.T) {
	_, err := Parse(context.Background(), failingReader{})

	if err == nil {
		t.Fatal("reader failure ignored")
	}

	if strings.Contains(err.Error(), "PRIVATE_SENTINEL") {
		t.Fatal("reader error exposed source content")
	}
}

func TestTimestampNormalized(t *testing.T) {
	s := strings.ReplaceAll(
		sample, "12:00:00Z", "13:00:00+01:00",
	)

	o, err := parseText(s)

	if err != nil {
		t.Fatal(err)
	}

	want := time.Date(
		2026, 12, 1, 12, 0, 0, 0, time.UTC,
	)

	if o.ObservedAt != want {
		t.Fatalf("unexpected timestamp: %v", o.ObservedAt)
	}
}

func TestC04TimestampUTCRepresentability(t *testing.T) {
	invalidTimestamps := []struct {
		name string
		ts   string
	}{
		{"upper crossing to year 10000", "9999-12-31T23:30:00-01:00"},
		{"upper exact midnight crossing", "9999-12-31T23:00:00-01:00"},
		{"lower crossing to year -1", "0000-01-01T00:30:00+01:00"},
		{"lower nanosecond crossing to year -1", "0000-01-01T00:59:59.999999999+01:00"},
	}

	for _, tc := range invalidTimestamps {
		t.Run("reject "+tc.name, func(t *testing.T) {
			s := strings.ReplaceAll(sample, "2026-12-01T12:00:00Z", tc.ts)
			_, err := parseText(s)
			if err == nil || !errors.Is(err, ErrInvalidData) {
				t.Fatalf("expected ErrInvalidData for %s, got %v", tc.ts, err)
			}
		})
	}

	validTimestamps := []struct {
		name string
		ts   string
		want time.Time
	}{
		{
			"upper valid neighbor with fractional precision",
			"9999-12-31T22:59:59.123456789-01:00",
			time.Date(9999, 12, 31, 23, 59, 59, 123456789, time.UTC),
		},
		{
			"lower valid neighbor with fractional precision",
			"0000-01-01T01:00:00.987654321+01:00",
			time.Date(0, 1, 1, 0, 0, 0, 987654321, time.UTC),
		},
		{
			"ordinary offset with fractional precision",
			"2026-12-01T13:00:00.123456789+01:00",
			time.Date(2026, 12, 1, 12, 0, 0, 123456789, time.UTC),
		},
	}

	for _, tc := range validTimestamps {
		t.Run("accept "+tc.name, func(t *testing.T) {
			s := strings.ReplaceAll(sample, "2026-12-01T12:00:00Z", tc.ts)
			o, err := parseText(s)
			if err != nil {
				t.Fatalf("valid timestamp %s rejected: %v", tc.ts, err)
			}
			if !o.ObservedAt.Equal(tc.want) || o.ObservedAt.Location() != time.UTC {
				t.Fatalf("got %v, want %v", o.ObservedAt, tc.want)
			}
		})
	}
}

func checkExactMeasurement[T comparable](
	m telemetry.Measurement[T],
	wantValue T,
	wantProv telemetry.Provenance,
	wantSource string,
	wantAt time.Time,
	wantBasis string,
) error {
	if m.Value == nil || *m.Value != wantValue {
		return errors.New("unexpected measurement value")
	}
	if m.Provenance != wantProv {
		return errors.New("unexpected measurement provenance")
	}
	if m.Source != wantSource {
		return errors.New("unexpected measurement source")
	}
	if m.ObservedAt == nil || !m.ObservedAt.Equal(wantAt) || m.ObservedAt.Location() != time.UTC {
		return errors.New("unexpected measurement UTC timestamp")
	}
	if m.Basis != wantBasis {
		return errors.New("unexpected measurement derivation basis")
	}
	return nil
}

func checkExactUnavailable[T any](
	m telemetry.Measurement[T],
	wantSource string,
) error {
	if m.Value != nil {
		return errors.New("unavailable measurement unexpectedly has value")
	}
	if m.Provenance != telemetry.ProvenanceUnavailable {
		return errors.New("unexpected provenance for unavailable measurement")
	}
	if m.Source != wantSource {
		return errors.New("unexpected source for unavailable measurement")
	}
	if m.ObservedAt != nil {
		return errors.New("unavailable measurement unexpectedly has timestamp")
	}
	if m.Basis != "" {
		return errors.New("unavailable measurement unexpectedly has basis")
	}
	return nil
}

func TestD02CodexProvenanceAndSelection(t *testing.T) {
	t.Run("cumulative_only_with_measured_zero_and_unavailable", func(t *testing.T) {
		raw := `{"timestamp":"2026-12-02T10:15:30.25Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":500,"cached_input_tokens":0,"total_tokens":500}}}}`
		wantAt := time.Date(2026, 12, 2, 10, 15, 30, 250000000, time.UTC)
		const base = "codex.session.token_count.info.total_token_usage"

		o, err := parseText(raw)
		if err != nil {
			t.Fatal(err)
		}
		if !o.ObservedAt.Equal(wantAt) || o.ObservedAt.Location() != time.UTC {
			t.Fatalf("ObservedAt = %v; want %v", o.ObservedAt, wantAt)
		}
		if len(o.Tokens) != 1 || len(o.Quotas) != 0 {
			t.Fatalf("tokens=%d quotas=%d; want 1, 0", len(o.Tokens), len(o.Quotas))
		}
		if err := checkExactUnavailable(o.Context.CapacityTokens, "codex.session.token_count.info.model_context_window"); err != nil {
			t.Fatalf("CapacityTokens: %v (%+v)", err, o.Context.CapacityTokens)
		}

		tok := o.Tokens[0]
		if err := checkExactMeasurement(tok.Input, int64(500), telemetry.ProvenanceObserved, base+".input_tokens", wantAt, ""); err != nil {
			t.Fatalf("Input: %v (%+v)", err, tok.Input)
		}
		if err := checkExactMeasurement(tok.CachedInput, int64(0), telemetry.ProvenanceObserved, base+".cached_input_tokens", wantAt, ""); err != nil {
			t.Fatalf("CachedInput: %v (%+v)", err, tok.CachedInput)
		}
		if err := checkExactUnavailable(tok.Output, base+".output_tokens"); err != nil {
			t.Fatalf("Output: %v (%+v)", err, tok.Output)
		}
		if err := checkExactMeasurement(tok.Total, int64(500), telemetry.ProvenanceObserved, base+".total_tokens", wantAt, ""); err != nil {
			t.Fatalf("Total: %v (%+v)", err, tok.Total)
		}
		if err := checkExactUnavailable(tok.UncachedInput, base); err != nil {
			t.Fatalf("UncachedInput: %v (%+v)", err, tok.UncachedInput)
		}
		if err := checkExactUnavailable(tok.Scope, base); err != nil {
			t.Fatalf("Scope: %v (%+v)", err, tok.Scope)
		}
		if err := checkExactUnavailable(tok.ScopeID, base); err != nil {
			t.Fatalf("ScopeID: %v (%+v)", err, tok.ScopeID)
		}
	})

	t.Run("last_only_without_cumulative_or_quotas", func(t *testing.T) {
		raw := `{"timestamp":"2026-12-02T11:00:00-02:00","type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":0,"output_tokens":42,"total_tokens":42}}}}`
		wantAt := time.Date(2026, 12, 2, 13, 0, 0, 0, time.UTC)
		const base = "codex.session.token_count.info.last_token_usage"

		o, err := parseText(raw)
		if err != nil {
			t.Fatal(err)
		}
		if !o.ObservedAt.Equal(wantAt) || o.ObservedAt.Location() != time.UTC {
			t.Fatalf("ObservedAt = %v; want %v", o.ObservedAt, wantAt)
		}
		if len(o.Tokens) != 1 || len(o.Quotas) != 0 {
			t.Fatalf("tokens=%d quotas=%d; want 1, 0", len(o.Tokens), len(o.Quotas))
		}

		tok := o.Tokens[0]
		if err := checkExactMeasurement(tok.Input, int64(0), telemetry.ProvenanceObserved, base+".input_tokens", wantAt, ""); err != nil {
			t.Fatalf("Input: %v (%+v)", err, tok.Input)
		}
		if err := checkExactUnavailable(tok.CachedInput, base+".cached_input_tokens"); err != nil {
			t.Fatalf("CachedInput: %v (%+v)", err, tok.CachedInput)
		}
		if err := checkExactMeasurement(tok.Output, int64(42), telemetry.ProvenanceObserved, base+".output_tokens", wantAt, ""); err != nil {
			t.Fatalf("Output: %v (%+v)", err, tok.Output)
		}
		if err := checkExactMeasurement(tok.Total, int64(42), telemetry.ProvenanceObserved, base+".total_tokens", wantAt, ""); err != nil {
			t.Fatalf("Total: %v (%+v)", err, tok.Total)
		}
		if err := checkExactUnavailable(tok.UncachedInput, base); err != nil {
			t.Fatalf("UncachedInput: %v (%+v)", err, tok.UncachedInput)
		}
	})

	t.Run("combined_exact_sources_bases_and_zero_vs_unavailable", func(t *testing.T) {
		raw := `{"timestamp":"2026-12-03T14:30:00+02:00","type":"event_msg","payload":{"type":"token_count","info":{"model_context_window":200000,"total_token_usage":{"input_tokens":1200,"cached_input_tokens":0,"output_tokens":300,"total_tokens":1500},"last_token_usage":{"input_tokens":100,"cached_input_tokens":50,"output_tokens":0,"total_tokens":100}},"rate_limits":{"primary":{"used_percent":100,"window_minutes":300,"resets_at":1796144400},"secondary":{"used_percent":0,"window_minutes":10080}}}}`
		wantAt := time.Date(2026, 12, 3, 12, 30, 0, 0, time.UTC)

		o, err := parseText(raw)
		if err != nil {
			t.Fatal(err)
		}
		if !o.ObservedAt.Equal(wantAt) || o.ObservedAt.Location() != time.UTC {
			t.Fatalf("ObservedAt = %v; want %v", o.ObservedAt, wantAt)
		}
		if err := checkExactMeasurement(o.Context.CapacityTokens, int64(200000), telemetry.ProvenanceObserved, "codex.session.token_count.info.model_context_window", wantAt, ""); err != nil {
			t.Fatalf("CapacityTokens: %v", err)
		}
		if err := checkExactUnavailable(o.Context.OccupiedTokens, ""); err != nil {
			t.Fatalf("OccupiedTokens: %v", err)
		}
		if err := checkExactUnavailable(o.Context.Percentage, ""); err != nil {
			t.Fatalf("Percentage: %v", err)
		}

		if len(o.Tokens) != 2 || len(o.Quotas) != 2 {
			t.Fatalf("tokens=%d quotas=%d; want 2, 2", len(o.Tokens), len(o.Quotas))
		}

		const totalBase = "codex.session.token_count.info.total_token_usage"
		const lastBase = "codex.session.token_count.info.last_token_usage"
		if err := checkExactMeasurement(o.Tokens[0].Input, int64(1200), telemetry.ProvenanceObserved, totalBase+".input_tokens", wantAt, ""); err != nil {
			t.Fatalf("Tokens[0].Input: %v", err)
		}
		if err := checkExactMeasurement(o.Tokens[0].CachedInput, int64(0), telemetry.ProvenanceObserved, totalBase+".cached_input_tokens", wantAt, ""); err != nil {
			t.Fatalf("Tokens[0].CachedInput: %v", err)
		}
		if err := checkExactMeasurement(o.Tokens[0].Output, int64(300), telemetry.ProvenanceObserved, totalBase+".output_tokens", wantAt, ""); err != nil {
			t.Fatalf("Tokens[0].Output: %v", err)
		}
		if err := checkExactMeasurement(o.Tokens[0].Total, int64(1500), telemetry.ProvenanceObserved, totalBase+".total_tokens", wantAt, ""); err != nil {
			t.Fatalf("Tokens[0].Total: %v", err)
		}
		if err := checkExactMeasurement(o.Tokens[1].Output, int64(0), telemetry.ProvenanceObserved, lastBase+".output_tokens", wantAt, ""); err != nil {
			t.Fatalf("Tokens[1].Output: %v", err)
		}
		if err := checkExactMeasurement(o.Tokens[1].Total, int64(100), telemetry.ProvenanceObserved, lastBase+".total_tokens", wantAt, ""); err != nil {
			t.Fatalf("Tokens[1].Total: %v", err)
		}

		const primaryBase = "codex.session.token_count.rate_limits.primary"
		const secondaryBase = "codex.session.token_count.rate_limits.secondary"
		if err := checkExactMeasurement(o.Quotas[0].ID, "primary", telemetry.ProvenanceDerived, primaryBase, wantAt, "source window field name"); err != nil {
			t.Fatalf("Quotas[0].ID: %v", err)
		}
		if err := checkExactMeasurement(o.Quotas[0].RemainingPct, float64(0), telemetry.ProvenanceDerived, primaryBase+".used_percent", wantAt, "100 minus reported used percentage"); err != nil {
			t.Fatalf("Quotas[0].RemainingPct: %v", err)
		}
		if err := checkExactMeasurement(o.Quotas[0].DurationSeconds, int64(18000), telemetry.ProvenanceDerived, primaryBase+".window_minutes", wantAt, "reported minutes multiplied by 60"); err != nil {
			t.Fatalf("Quotas[0].DurationSeconds: %v", err)
		}
		if err := checkExactMeasurement(o.Quotas[0].ResetsAt, time.Unix(1796144400, 0).UTC(), telemetry.ProvenanceDerived, primaryBase+".resets_at", wantAt, "Unix seconds converted to UTC"); err != nil {
			t.Fatalf("Quotas[0].ResetsAt: %v", err)
		}
		if err := checkExactUnavailable(o.Quotas[0].Kind, primaryBase); err != nil {
			t.Fatalf("Quotas[0].Kind: %v", err)
		}
		if err := checkExactUnavailable(o.Quotas[0].Remaining, primaryBase); err != nil {
			t.Fatalf("Quotas[0].Remaining: %v", err)
		}
		if err := checkExactUnavailable(o.Quotas[0].Limit, primaryBase); err != nil {
			t.Fatalf("Quotas[0].Limit: %v", err)
		}

		if err := checkExactMeasurement(o.Quotas[1].ID, "secondary", telemetry.ProvenanceDerived, secondaryBase, wantAt, "source window field name"); err != nil {
			t.Fatalf("Quotas[1].ID: %v", err)
		}
		if err := checkExactMeasurement(o.Quotas[1].RemainingPct, float64(100), telemetry.ProvenanceDerived, secondaryBase+".used_percent", wantAt, "100 minus reported used percentage"); err != nil {
			t.Fatalf("Quotas[1].RemainingPct: %v", err)
		}
		if err := checkExactMeasurement(o.Quotas[1].DurationSeconds, int64(604800), telemetry.ProvenanceDerived, secondaryBase+".window_minutes", wantAt, "reported minutes multiplied by 60"); err != nil {
			t.Fatalf("Quotas[1].DurationSeconds: %v", err)
		}
		if err := checkExactUnavailable(o.Quotas[1].ResetsAt, secondaryBase); err != nil {
			t.Fatalf("Quotas[1].ResetsAt: %v", err)
		}
	})

	t.Run("equal_timestamp_last_record_wins_without_backfill", func(t *testing.T) {
		first := sample
		second := `{"timestamp":"2026-12-01T13:00:00+01:00","type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":77,"total_tokens":77}}}}`
		wantAt := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
		const lastBase = "codex.session.token_count.info.last_token_usage"

		o, err := parseText(first + "\n" + second)
		if err != nil {
			t.Fatal(err)
		}
		if !o.ObservedAt.Equal(wantAt) || o.ObservedAt.Location() != time.UTC {
			t.Fatalf("ObservedAt = %v; want %v", o.ObservedAt, wantAt)
		}
		if len(o.Tokens) != 1 || len(o.Quotas) != 0 {
			t.Fatalf("backfill or selection failure: tokens=%d quotas=%d", len(o.Tokens), len(o.Quotas))
		}
		if err := checkExactUnavailable(o.Context.CapacityTokens, "codex.session.token_count.info.model_context_window"); err != nil {
			t.Fatalf("CapacityTokens backfilled: %v", err)
		}
		if err := checkExactMeasurement(o.Tokens[0].Input, int64(77), telemetry.ProvenanceObserved, lastBase+".input_tokens", wantAt, ""); err != nil {
			t.Fatalf("Tokens[0].Input: %v", err)
		}
		if err := checkExactMeasurement(o.Tokens[0].Total, int64(77), telemetry.ProvenanceObserved, lastBase+".total_tokens", wantAt, ""); err != nil {
			t.Fatalf("Tokens[0].Total: %v", err)
		}
		if err := checkExactUnavailable(o.Tokens[0].CachedInput, lastBase+".cached_input_tokens"); err != nil {
			t.Fatalf("Tokens[0].CachedInput backfilled: %v", err)
		}
	})

	t.Run("assertion_controls_reject_semantic_drift", func(t *testing.T) {
		at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
		zero := int64(0)
		m := telemetry.Measurement[int64]{
			Value:      &zero,
			Provenance: telemetry.ProvenanceDerived,
			Source:     "expected.source",
			ObservedAt: &at,
			Basis:      "expected basis",
		}

		if err := checkExactMeasurement(m, int64(0), telemetry.ProvenanceDerived, "wrong.source", at, "expected basis"); err == nil {
			t.Error("failed to reject wrong source label")
		}
		if err := checkExactMeasurement(m, int64(0), telemetry.ProvenanceDerived, "expected.source", at, "wrong basis"); err == nil {
			t.Error("failed to reject wrong derivation basis")
		}
		if err := checkExactMeasurement(m, int64(0), telemetry.ProvenanceObserved, "expected.source", at, "expected basis"); err == nil {
			t.Error("failed to reject wrong provenance")
		}
		if err := checkExactMeasurement(m, int64(0), telemetry.ProvenanceDerived, "expected.source", at.Add(time.Second), "expected basis"); err == nil {
			t.Error("failed to reject wrong timestamp")
		}
		if err := checkExactUnavailable(m, "expected.source"); err == nil {
			t.Error("failed to distinguish measured zero from unavailable")
		}
	})
}
