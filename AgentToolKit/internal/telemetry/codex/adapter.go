package codex

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"agentfoundry.local/agenttoolkit/internal/telemetry"
	"github.com/klauspost/compress/zstd"
)

const (
	AdapterID      = "codex"
	AdapterVersion = "0.1"

	MaxSourceBytes   = 256 * 1024 * 1024
	DecoderMaxMemory = 64 * 1024 * 1024
	DecoderMaxWindow = 32 * 1024 * 1024
)

var (
	ErrInvalidRequest    = errors.New("invalid Codex collection request")
	ErrUnsupportedSource = errors.New("unsupported Codex source")
	ErrSourceOpen        = errors.New("unable to open Codex source")
	ErrSourceLimit       = errors.New("Codex source size limit exceeded")
	ErrSourceChanged     = errors.New("Codex source changed during collection")
	ErrDecoder           = errors.New("unable to initialize Codex decoder")
)

// Adapter collects historical telemetry from an explicitly
// selected local JSONL or Zstandard-compressed JSONL file.
//
// It does not discover sessions, execute external programs,
// access provider APIs or modify source artifacts.
type Adapter struct{}

var _ telemetry.Adapter = Adapter{}

func (Adapter) Descriptor() telemetry.AdapterDescriptor {
	return telemetry.AdapterDescriptor{
		ID:      AdapterID,
		Version: AdapterVersion,
		Capabilities: telemetry.Capabilities{
			Identity:    telemetry.CapabilityUnsupported,
			Reasoning:   telemetry.CapabilityUnsupported,
			Context:     telemetry.CapabilitySupported,
			Consumption: telemetry.CapabilitySupported,
			Quota:       telemetry.CapabilitySupported,
			Execution:   telemetry.CapabilityUnsupported,
		},
	}
}

// contextReader checks cancellation before each underlying read.
// It cannot interrupt an operating-system read already in progress.
type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}

	return r.reader.Read(p)
}

func (a Adapter) Collect(
	ctx context.Context,
	request telemetry.CollectionRequest,
) (telemetry.Observation, error) {
	empty := telemetry.Observation{}

	if err := ctx.Err(); err != nil {
		return empty, err
	}

	if errs := telemetry.ValidateRequest(
		request, a.Descriptor(),
	); len(errs) != 0 {
		return empty, ErrInvalidRequest
	}

	target := request.Target
	if !utf8.ValidString(target) {
		return empty, ErrInvalidRequest
	}
	lower := strings.ToLower(target)
	compressed := strings.HasSuffix(lower, ".jsonl.zst")

	if !compressed && !strings.HasSuffix(lower, ".jsonl") {
		return empty, ErrUnsupportedSource
	}

	before, err := os.Lstat(target)

	if err != nil {
		return empty, ErrSourceOpen
	}

	// Reject final-component symlinks and non-regular files.
	if !before.Mode().IsRegular() {
		return empty, ErrUnsupportedSource
	}

	if before.Size() > MaxSourceBytes {
		return empty, ErrSourceLimit
	}

	file, err := os.Open(target)

	if err != nil {
		return empty, ErrSourceOpen
	}

	defer file.Close()

	opened, err := file.Stat()

	if err != nil {
		return empty, ErrSourceOpen
	}

	if !opened.Mode().IsRegular() ||
		!os.SameFile(before, opened) ||
		before.Size() != opened.Size() ||
		!before.ModTime().Equal(opened.ModTime()) {
		return empty, ErrSourceChanged
	}

	limited := &io.LimitedReader{
		R: contextReader{ctx: ctx, reader: file},
		N: MaxSourceBytes + 1,
	}

	var reader io.Reader = limited

	if compressed {
		decoder, err := zstd.NewReader(
			reader,
			zstd.WithDecoderConcurrency(1),
			zstd.WithDecoderLowmem(true),
			zstd.WithDecoderMaxMemory(DecoderMaxMemory),
			zstd.WithDecoderMaxWindow(DecoderMaxWindow),
		)

		if err != nil {
			if ctx.Err() != nil {
				return empty, ctx.Err()
			}

			return empty, ErrDecoder
		}

		defer decoder.Close()
		reader = decoder
	}

	observation, parseErr := Parse(
		ctx,
		contextReader{ctx: ctx, reader: reader},
	)

	if err := ctx.Err(); err != nil {
		return empty, err
	}

	if limited.N == 0 {
		return empty, ErrSourceLimit
	}

	after, err := file.Stat()

	if err != nil {
		return empty, ErrSourceChanged
	}

	current, err := os.Lstat(target)

	if err != nil ||
		!current.Mode().IsRegular() ||
		!os.SameFile(opened, current) ||
		opened.Size() != after.Size() ||
		!opened.ModTime().Equal(after.ModTime()) ||
		opened.Size() != current.Size() ||
		!opened.ModTime().Equal(current.ModTime()) {
		return empty, ErrSourceChanged
	}

	if parseErr != nil {
		return empty, parseErr
	}

	return observation, nil
}
