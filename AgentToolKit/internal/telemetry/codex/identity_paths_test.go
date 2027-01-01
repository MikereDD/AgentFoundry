package codex

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"agentfoundry.local/agenttoolkit/internal/telemetry"
)

func TestC03AdapterPathIdentity(t *testing.T) {
	for _, name := range []string{"id-\xfe", "id-\xff", "id-\ufffd", "id-Ω日本", "id-é", "id-e\u0301"} {
		t.Run(fmt.Sprintf("%x", name), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), name+".jsonl")
			if name == "id-\xfe" || name == "id-\xff" {
				_, err := (Adapter{}).Collect(context.Background(), telemetry.CollectionRequest{AdapterID: AdapterID, Target: path})
				if !errors.Is(err, ErrInvalidRequest) {
					t.Fatalf("invalid path must fail before source lookup, got %v", err)
				}
			} else {
				path = writeFixture(t, name+".jsonl", []byte(sample+"\n"))
				got, err := collectFile(context.Background(), path)
				if err != nil || len(got.Tokens) != 2 {
					t.Fatalf("valid source rejected: %v", err)
				}
			}
		})
	}
}
