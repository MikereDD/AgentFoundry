package codex

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"agentfoundry.local/agenttoolkit/internal/telemetry"
	"github.com/klauspost/compress/zstd"
)

func TestAdapterSourceSizeBoundary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "oversized.jsonl.zst")

	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}

	err = file.Truncate(int64(MaxSourceBytes) + 1)
	closeErr := file.Close()

	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}

	observation, err := collectFile(context.Background(), path)

	if !errors.Is(err, ErrSourceLimit) {
		t.Fatalf("expected source size rejection; got %v", err)
	}

	if !reflect.DeepEqual(observation, telemetry.Observation{}) {
		t.Fatal("rejected source returned an observation")
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if info.Size() != int64(MaxSourceBytes)+1 {
		t.Fatal("source size changed")
	}
}

func TestAdapterDecoderWindowBoundary(t *testing.T) {
	// Valid Zstandard frame containing an uncompressed
	// final block. Only the advertised window differs.
	data := []byte(sample + "\n")
	size := uint32(len(data))

	makeFrame := func(window byte) []byte {
		block := (size << 3) | 1

		frame := []byte{
			0x28, 0xb5, 0x2f, 0xfd,
			0x00, window,
			byte(block),
			byte(block >> 8),
			byte(block >> 16),
		}

		return append(frame, data...)
	}

	// Window descriptor 120 represents 32 MiB.
	// Descriptor 121 represents 36 MiB.
	accepted := makeFrame(120)
	rejected := makeFrame(121)

	// Independently establish that both fixtures decode
	// successfully when the larger window is permitted.
	for _, frame := range [][]byte{accepted, rejected} {
		decoder, err := zstd.NewReader(
			bytes.NewReader(frame),
			zstd.WithDecoderConcurrency(1),
			zstd.WithDecoderMaxMemory(DecoderMaxMemory),
			zstd.WithDecoderMaxWindow(64*1024*1024),
		)
		if err != nil {
			t.Fatal(err)
		}

		decoded, err := decoder.DecodeAll(frame, nil)
		decoder.Close()

		if err != nil {
			t.Fatalf("invalid qualification fixture: %v", err)
		}

		if !bytes.Equal(decoded, data) {
			t.Fatal("fixture content mismatch")
		}
	}

	path := writeFixture(t, "accepted.jsonl.zst", accepted)

	observation, err := collectFile(context.Background(), path)
	if err != nil {
		t.Fatalf("permitted decoder window rejected: %v", err)
	}

	expected, err := parseText(sample)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(observation, expected) {
		t.Fatal("accepted frame observation mismatch")
	}

	path = writeFixture(t, "rejected.jsonl.zst", rejected)

	observation, err = collectFile(context.Background(), path)
	if err == nil {
		t.Fatal("oversized decoder window accepted")
	}

	if !reflect.DeepEqual(observation, telemetry.Observation{}) {
		t.Fatal("rejected frame returned an observation")
	}
}

func TestAdapterFinalSymlinkRejected(t *testing.T) {
	data := []byte(sample + "\n")
	target := writeFixture(t, "target.jsonl", data)
	link := filepath.Join(t.TempDir(), "link.jsonl")

	if err := os.Symlink(target, link); err != nil {
		if errors.Is(err, os.ErrPermission) {
			t.Skipf("symbolic link creation unavailable: %v", err)
		}
		t.Fatal(err)
	}

	observation, err := collectFile(context.Background(), link)

	if !errors.Is(err, ErrUnsupportedSource) {
		t.Fatalf("expected symbolic link rejection; got %v", err)
	}

	if !reflect.DeepEqual(observation, telemetry.Observation{}) {
		t.Fatal("rejected symbolic link returned an observation")
	}

	actual, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(actual, data) {
		t.Fatal("symbolic link target changed")
	}
}
