package codex

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/telemetry"
	"github.com/klauspost/compress/zstd"
)

func writeFixture(
	t *testing.T,
	name string,
	data []byte,
) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)

	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

	return path
}

func collectFile(
	ctx context.Context,
	path string,
) (telemetry.Observation, error) {
	return (Adapter{}).Collect(
		ctx,
		telemetry.CollectionRequest{
			AdapterID: AdapterID,
			Target:    path,
		},
	)
}

func compressFixture(t *testing.T, data []byte) []byte {
	t.Helper()

	encoder, err := zstd.NewWriter(
		nil,
		zstd.WithEncoderConcurrency(1),
	)

	if err != nil {
		t.Fatal(err)
	}

	defer encoder.Close()

	return encoder.EncodeAll(data, nil)
}

func TestAdapterDescriptor(t *testing.T) {
	d := (Adapter{}).Descriptor()

	if errs := telemetry.ValidateDescriptor(d); len(errs) != 0 {
		t.Fatal(errs)
	}

	if d.ID != AdapterID || d.Version != AdapterVersion {
		t.Fatal("incorrect adapter identity")
	}

	expected := telemetry.Capabilities{
		Identity:    telemetry.CapabilityUnsupported,
		Reasoning:   telemetry.CapabilityUnsupported,
		Context:     telemetry.CapabilitySupported,
		Consumption: telemetry.CapabilitySupported,
		Quota:       telemetry.CapabilitySupported,
		Execution:   telemetry.CapabilityUnsupported,
	}

	if d.Capabilities != expected {
		t.Fatal("incorrect capability declaration")
	}
}

func TestAdapterPlainAndCompressedEquivalent(t *testing.T) {
	data := []byte(sample + "\n")
	compressed := compressFixture(t, data)

	plainPath := writeFixture(t, "session.jsonl", data)
	compressedPath := writeFixture(
		t, "session.jsonl.zst", compressed,
	)

	plain, err := collectFile(context.Background(), plainPath)

	if err != nil {
		t.Fatal(err)
	}

	decoded, err := collectFile(
		context.Background(), compressedPath,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(plain, decoded) {
		t.Fatal("compressed and plain observations differ")
	}

	expected, err := parseText(sample)

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(plain, expected) {
		t.Fatal("adapter and parser observations differ")
	}

	for _, fixture := range []struct {
		path string
		data []byte
	}{
		{plainPath, data},
		{compressedPath, compressed},
	} {
		actual, err := os.ReadFile(fixture.path)

		if err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(actual, fixture.data) {
			t.Fatal("source content changed")
		}
	}
}

func TestAdapterInvalidRequest(t *testing.T) {
	cases := []telemetry.CollectionRequest{
		{AdapterID: "wrong", Target: "session.jsonl"},
		{AdapterID: AdapterID, Target: ""},
		{AdapterID: AdapterID, Target: "bad\x00.jsonl"},
	}

	for _, request := range cases {
		_, err := (Adapter{}).Collect(
			context.Background(), request,
		)

		if !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("expected invalid request; got %v", err)
		}
	}
}

func TestAdapterUnsupportedSource(t *testing.T) {
	path := writeFixture(t, "session.txt", []byte(sample))

	_, err := collectFile(context.Background(), path)

	if !errors.Is(err, ErrUnsupportedSource) {
		t.Fatalf("expected unsupported source; got %v", err)
	}

	directory := filepath.Join(t.TempDir(), "directory.jsonl")

	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}

	_, err = collectFile(context.Background(), directory)

	if !errors.Is(err, ErrUnsupportedSource) {
		t.Fatalf("expected directory rejection; got %v", err)
	}
}

func TestAdapterMissingSource(t *testing.T) {
	path := filepath.Join(
		t.TempDir(), "PRIVATE_SENTINEL.jsonl",
	)

	_, err := collectFile(context.Background(), path)

	if !errors.Is(err, ErrSourceOpen) {
		t.Fatalf("expected source open failure; got %v", err)
	}

	if strings.Contains(err.Error(), "PRIVATE_SENTINEL") {
		t.Fatal("source path leaked")
	}
}

func TestAdapterCorruptCompressedSource(t *testing.T) {
	path := writeFixture(
		t, "session.jsonl.zst", []byte("PRIVATE_SENTINEL"),
	)

	_, err := collectFile(context.Background(), path)

	if err == nil {
		t.Fatal("invalid compressed input accepted")
	}

	if strings.Contains(err.Error(), "PRIVATE_SENTINEL") {
		t.Fatal("compressed content leaked")
	}
}

func TestAdapterTruncatedCompressedSource(t *testing.T) {
	data := compressFixture(t, []byte(sample))
	path := writeFixture(
		t, "session.jsonl.zst", data[:len(data)/2],
	)

	_, err := collectFile(context.Background(), path)

	if err == nil {
		t.Fatal("truncated compressed input accepted")
	}
}

func TestAdapterNoTelemetry(t *testing.T) {
	path := writeFixture(
		t, "session.jsonl",
		[]byte(`{"type":"session_meta","payload":{}}`),
	)

	_, err := collectFile(context.Background(), path)

	if !errors.Is(err, ErrNoTelemetry) {
		t.Fatalf("expected no telemetry; got %v", err)
	}
}

func TestAdapterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := collectFile(ctx, "missing.jsonl")

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation; got %v", err)
	}
}

func TestContextReaderCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	r := contextReader{
		ctx:    ctx,
		reader: strings.NewReader("abcdef"),
	}

	buf := make([]byte, 3)

	n, err := r.Read(buf)

	if err != nil || n != 3 {
		t.Fatal("initial read failed")
	}

	cancel()

	n, err = r.Read(buf)

	if n != 0 || !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled read was not rejected")
	}
}

// Generates bounded test input without allocating hundreds
// of megabytes in a single buffer.
type blankReader struct {
	remaining int64
}

func (r *blankReader) Read(p []byte) (int, error) {
	if r.remaining == 0 {
		return 0, io.EOF
	}

	n := len(p)

	if int64(n) > r.remaining {
		n = int(r.remaining)
	}

	for i := 0; i < n; i++ {
		p[i] = '\n'
	}

	r.remaining -= int64(n)

	return n, nil
}

func TestParserTotalInputBoundary(t *testing.T) {
	for _, tc := range []struct {
		name string
		size int64
		want error
	}{
		{"exact limit", MaxInputBytes, ErrNoTelemetry},
		{"over limit", MaxInputBytes + 1, ErrInputLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(
				context.Background(),
				&blankReader{remaining: tc.size},
			)

			if !errors.Is(err, tc.want) {
				t.Fatalf("expected %v; got %v", tc.want, err)
			}
		})
	}
}

type cancellingReader struct {
	cancel context.CancelFunc
}

func (r cancellingReader) Read(p []byte) (int, error) {
	n := copy(p, sample+"\n")
	r.cancel()
	return n, nil
}

func TestParserMidStreamCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_, err := Parse(
		ctx,
		cancellingReader{cancel: cancel},
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation; got %v", err)
	}
}

func TestD02AdapterIndependentSemanticExpectations(t *testing.T) {
	t.Run("combined_plain_and_zst_independent_oracle", func(t *testing.T) {
		raw := []byte(sample + "\n")
		wantAt := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

		fixtures := []struct {
			name string
			path string
		}{
			{"plain", writeFixture(t, "combined.jsonl", raw)},
			{"zst", writeFixture(t, "combined.jsonl.zst", compressFixture(t, raw))},
		}

		for _, fx := range fixtures {
			t.Run(fx.name, func(t *testing.T) {
				o, err := collectFile(context.Background(), fx.path)
				if err != nil {
					t.Fatal(err)
				}
				if !o.ObservedAt.Equal(wantAt) || o.ObservedAt.Location() != time.UTC {
					t.Fatalf("ObservedAt = %v; want %v", o.ObservedAt, wantAt)
				}
				if err := checkExactMeasurement(o.Context.CapacityTokens, int64(100000), telemetry.ProvenanceObserved, "codex.session.token_count.info.model_context_window", wantAt, ""); err != nil {
					t.Fatalf("CapacityTokens: %v", err)
				}
				if len(o.Tokens) != 2 || len(o.Quotas) != 2 {
					t.Fatalf("tokens=%d quotas=%d; want 2, 2", len(o.Tokens), len(o.Quotas))
				}

				const totalBase = "codex.session.token_count.info.total_token_usage"
				const lastBase = "codex.session.token_count.info.last_token_usage"
				if err := checkExactMeasurement(o.Tokens[0].Input, int64(1000), telemetry.ProvenanceObserved, totalBase+".input_tokens", wantAt, ""); err != nil {
					t.Fatalf("Tokens[0].Input: %v", err)
				}
				if err := checkExactMeasurement(o.Tokens[0].CachedInput, int64(800), telemetry.ProvenanceObserved, totalBase+".cached_input_tokens", wantAt, ""); err != nil {
					t.Fatalf("Tokens[0].CachedInput: %v", err)
				}
				if err := checkExactMeasurement(o.Tokens[0].Output, int64(100), telemetry.ProvenanceObserved, totalBase+".output_tokens", wantAt, ""); err != nil {
					t.Fatalf("Tokens[0].Output: %v", err)
				}
				if err := checkExactMeasurement(o.Tokens[0].Total, int64(1100), telemetry.ProvenanceObserved, totalBase+".total_tokens", wantAt, ""); err != nil {
					t.Fatalf("Tokens[0].Total: %v", err)
				}
				if err := checkExactUnavailable(o.Tokens[0].UncachedInput, totalBase); err != nil {
					t.Fatalf("Tokens[0].UncachedInput: %v", err)
				}
				if err := checkExactMeasurement(o.Tokens[1].Total, int64(220), telemetry.ProvenanceObserved, lastBase+".total_tokens", wantAt, ""); err != nil {
					t.Fatalf("Tokens[1].Total: %v", err)
				}

				const primaryBase = "codex.session.token_count.rate_limits.primary"
				const secondaryBase = "codex.session.token_count.rate_limits.secondary"
				if err := checkExactMeasurement(o.Quotas[0].ID, "primary", telemetry.ProvenanceDerived, primaryBase, wantAt, "source window field name"); err != nil {
					t.Fatalf("Quotas[0].ID: %v", err)
				}
				if err := checkExactMeasurement(o.Quotas[0].RemainingPct, float64(60), telemetry.ProvenanceDerived, primaryBase+".used_percent", wantAt, "100 minus reported used percentage"); err != nil {
					t.Fatalf("Quotas[0].RemainingPct: %v", err)
				}
				if err := checkExactMeasurement(o.Quotas[0].DurationSeconds, int64(18000), telemetry.ProvenanceDerived, primaryBase+".window_minutes", wantAt, "reported minutes multiplied by 60"); err != nil {
					t.Fatalf("Quotas[0].DurationSeconds: %v", err)
				}
				if err := checkExactMeasurement(o.Quotas[0].ResetsAt, time.Unix(1796144400, 0).UTC(), telemetry.ProvenanceDerived, primaryBase+".resets_at", wantAt, "Unix seconds converted to UTC"); err != nil {
					t.Fatalf("Quotas[0].ResetsAt: %v", err)
				}
				if err := checkExactMeasurement(o.Quotas[1].RemainingPct, float64(75), telemetry.ProvenanceDerived, secondaryBase+".used_percent", wantAt, "100 minus reported used percentage"); err != nil {
					t.Fatalf("Quotas[1].RemainingPct: %v", err)
				}
				if err := checkExactUnavailable(o.Quotas[1].ResetsAt, secondaryBase); err != nil {
					t.Fatalf("Quotas[1].ResetsAt: %v", err)
				}
			})
		}
	})

	t.Run("equal_timestamp_last_only_zero_vs_unavailable_plain_and_zst", func(t *testing.T) {
		second := `{"timestamp":"2026-12-01T14:00:00+02:00","type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":0,"output_tokens":5,"total_tokens":5}}}}`
		raw := []byte(sample + "\n" + second + "\n")
		wantAt := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
		const lastBase = "codex.session.token_count.info.last_token_usage"

		fixtures := []struct {
			name string
			path string
		}{
			{"plain", writeFixture(t, "equal.jsonl", raw)},
			{"zst", writeFixture(t, "equal.jsonl.zst", compressFixture(t, raw))},
		}

		for _, fx := range fixtures {
			t.Run(fx.name, func(t *testing.T) {
				o, err := collectFile(context.Background(), fx.path)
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
					t.Fatalf("CapacityTokens: %v", err)
				}
				if err := checkExactMeasurement(o.Tokens[0].Input, int64(0), telemetry.ProvenanceObserved, lastBase+".input_tokens", wantAt, ""); err != nil {
					t.Fatalf("Tokens[0].Input: %v", err)
				}
				if err := checkExactUnavailable(o.Tokens[0].CachedInput, lastBase+".cached_input_tokens"); err != nil {
					t.Fatalf("Tokens[0].CachedInput: %v", err)
				}
				if err := checkExactMeasurement(o.Tokens[0].Output, int64(5), telemetry.ProvenanceObserved, lastBase+".output_tokens", wantAt, ""); err != nil {
					t.Fatalf("Tokens[0].Output: %v", err)
				}
				if err := checkExactMeasurement(o.Tokens[0].Total, int64(5), telemetry.ProvenanceObserved, lastBase+".total_tokens", wantAt, ""); err != nil {
					t.Fatalf("Tokens[0].Total: %v", err)
				}
			})
		}
	})
}
