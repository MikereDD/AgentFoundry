package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/platform"
	"agentfoundry.local/agenttoolkit/internal/report"
)

type probeFailingWriter struct{}

func (probeFailingWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestSystemProbe(t *testing.T) {
	observed := time.Date(
		2026, 12, 28, 18, 0, 0, 0, time.UTC,
	)

	collect := func() (platform.SystemInfo, error) {
		return platform.SystemInfo{
			ObservedAt:           observed,
			Hostname:             "test-host",
			OS:                   "linux",
			Architecture:         "arm64",
			LogicalCPUsAvailable: 4,
			GoVersion:            "test-runtime",
			PID:                  12345,
		}, nil
	}

	fail := func() (platform.SystemInfo, error) {
		return platform.SystemInfo{},
			errors.New("simulated collection failure")
	}

	neverCollect := func() (platform.SystemInfo, error) {
		t.Error("collector must not be invoked")
		return platform.SystemInfo{}, errors.New("unexpected call")
	}

	t.Run("text success", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		code := runSystemProbeWithCollector(
			nil, &stdout, &stderr, collect,
		)

		if code != 0 || stderr.Len() != 0 {
			t.Fatalf("code=%d stderr=%q", code, stderr.String())
		}

		expected := []string{
			"Status:     ok",
			"Hostname:     test-host",
			"OS:           linux",
			"Architecture: arm64",
			"Logical CPUs: 4",
			"Go runtime:   test-runtime",
			"PID:          12345",
		}

		for _, value := range expected {
			if !strings.Contains(stdout.String(), value) {
				t.Errorf("missing output: %q", value)
			}
		}
	})

	t.Run("JSON success", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		code := runSystemProbeWithCollector(
			[]string{"--json"}, &stdout, &stderr, collect,
		)

		if code != 0 || stderr.Len() != 0 {
			t.Fatalf("code=%d stderr=%q", code, stderr.String())
		}

		var result report.Envelope[systemPayload]

		if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
			t.Fatal(err)
		}

		expected := systemPayload{
			Hostname:             "test-host",
			OS:                   "linux",
			Architecture:         "arm64",
			LogicalCPUsAvailable: 4,
			GoVersion:            "test-runtime",
			PID:                  12345,
		}

		if result.Status != report.StatusOK ||
			result.SchemaVersion != report.SchemaVersion ||
			result.Tool != "system-probe" ||
			result.ToolVersion != version ||
			result.Data == nil ||
			*result.Data != expected ||
			!result.ObservedAt.Equal(observed) ||
			result.Issues == nil ||
			len(result.Issues) != 0 {
			t.Fatal("incorrect JSON report")
		}
	})

	t.Run("help", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		code := runSystemProbeWithCollector(
			[]string{"--help"}, &stdout, &stderr, neverCollect,
		)

		if code != 0 || stderr.Len() != 0 ||
			!strings.Contains(stdout.String(), "Usage:") {
			t.Fatal("incorrect help response")
		}
	})

	t.Run("invalid arguments", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		code := runSystemProbeWithCollector(
			[]string{"--invalid"}, &stdout, &stderr, neverCollect,
		)

		if code != 2 || stdout.Len() != 0 ||
			!strings.Contains(stderr.String(), "invalid") {
			t.Fatal("incorrect argument rejection")
		}
	})

	t.Run("collection failure text", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		code := runSystemProbeWithCollector(
			nil, &stdout, &stderr, fail,
		)

		if code != 1 || stderr.Len() != 0 ||
			!strings.Contains(stdout.String(), "Status:     error") ||
			!strings.Contains(stdout.String(), "collection_failed") ||
			!strings.Contains(stdout.String(), "simulated collection failure") {
			t.Fatal("incorrect collection failure report")
		}
	})

	t.Run("collection failure JSON", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		code := runSystemProbeWithCollector(
			[]string{"--json"}, &stdout, &stderr, fail,
		)

		if code != 1 || stderr.Len() != 0 {
			t.Fatalf("code=%d stderr=%q", code, stderr.String())
		}

		var result report.Envelope[systemPayload]

		if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
			t.Fatal(err)
		}

		if result.Status != report.StatusError ||
			result.Data != nil ||
			len(result.Issues) != 1 ||
			result.Issues[0].Code != "collection_failed" ||
			result.Issues[0].Message != "simulated collection failure" {
			t.Fatal("incorrect JSON failure report")
		}
	})

	t.Run("output failure", func(t *testing.T) {
		var stderr bytes.Buffer

		code := runSystemProbeWithCollector(
			nil, probeFailingWriter{}, &stderr, collect,
		)

		if code != 1 ||
			!strings.Contains(stderr.String(), "report output failed") {
			t.Fatal("incorrect output failure handling")
		}
	})
}

type probeCustomErrorWriter struct {
	err error
}

func (w probeCustomErrorWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestC02SystemProbeTextSafety(t *testing.T) {
	observed := time.Date(
		2026, 12, 31, 18, 0, 0, 0, time.UTC,
	)

	adverseInfo := platform.SystemInfo{
		ObservedAt:           observed,
		Hostname:             "host-a\nStatus:     ok\r\x1b[31m",
		OS:                   "linux\t\\raw",
		Architecture:         "arm64\u2028next\u2029",
		LogicalCPUsAvailable: 8,
		GoVersion:            "go1.27\u202efake",
		PID:                  4321,
	}

	adverseCollect := func() (platform.SystemInfo, error) {
		return adverseInfo, nil
	}

	adverseErrMsg := "failed\nStatus:     ok\r\x1b[31m\\detail\u202e"
	adverseFail := func() (platform.SystemInfo, error) {
		return platform.SystemInfo{}, errors.New(adverseErrMsg)
	}

	ordinaryInfo := platform.SystemInfo{
		ObservedAt:           observed,
		Hostname:             "node-Ω日本",
		OS:                   "linux",
		Architecture:         "arm64",
		LogicalCPUsAvailable: 4,
		GoVersion:            "go1.27.5",
		PID:                  987,
	}

	ordinaryCollect := func() (platform.SystemInfo, error) {
		return ordinaryInfo, nil
	}

	t.Run("adverse metadata text escaped without extra lines", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		code := runSystemProbeWithCollector(
			nil, &stdout, &stderr, adverseCollect,
		)

		if code != 0 || stderr.Len() != 0 {
			t.Fatalf("code=%d stderr=%q", code, stderr.String())
		}

		out := stdout.String()
		for _, forbidden := range []string{"\r", "\x1b", "\u2028", "\u2029", "\u202e"} {
			if strings.Contains(out, forbidden) {
				t.Errorf("text output leaked raw control/format char %q: %q", forbidden, out)
			}
		}

		expectedLines := []string{
			"Hostname:     host-a\\nStatus:     ok\\r\\x1b[31m",
			"OS:           linux\\t\\\\raw",
			"Architecture: arm64\\u2028next\\u2029",
			"Go runtime:   go1.27\\u202efake",
		}
		for _, want := range expectedLines {
			if !strings.Contains(out, want) {
				t.Errorf("missing escaped line %q in:\n%s", want, out)
			}
		}

		lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		// 5 header lines + 1 blank line + 6 payload lines = 12 lines.
		if len(lines) != 12 {
			t.Errorf("line count = %d; want 12:\n%s", len(lines), out)
		}
	})

	t.Run("adverse metadata JSON preserved verbatim", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		code := runSystemProbeWithCollector(
			[]string{"--json"}, &stdout, &stderr, adverseCollect,
		)

		if code != 0 || stderr.Len() != 0 {
			t.Fatalf("code=%d stderr=%q", code, stderr.String())
		}

		var result report.Envelope[systemPayload]
		if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
			t.Fatal(err)
		}

		if result.Data == nil ||
			result.Data.Hostname != adverseInfo.Hostname ||
			result.Data.OS != adverseInfo.OS ||
			result.Data.Architecture != adverseInfo.Architecture ||
			result.Data.GoVersion != adverseInfo.GoVersion {
			t.Fatalf("JSON payload altered: %+v", result.Data)
		}
	})

	t.Run("adverse collection error text escaped", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		code := runSystemProbeWithCollector(
			nil, &stdout, &stderr, adverseFail,
		)

		if code != 1 || stderr.Len() != 0 {
			t.Fatalf("code=%d stderr=%q", code, stderr.String())
		}

		out := stdout.String()
		for _, forbidden := range []string{"\r", "\x1b", "\u202e"} {
			if strings.Contains(out, forbidden) {
				t.Errorf("error text leaked control char %q: %q", forbidden, out)
			}
		}

		want := "[collection_failed] failed\\nStatus:     ok\\r\\x1b[31m\\\\detail\\u202e"
		if !strings.Contains(out, want) {
			t.Errorf("missing escaped issue %q in:\n%s", want, out)
		}
	})

	t.Run("adverse collection error JSON preserved verbatim", func(t *testing.T) {
		var stdout, stderr bytes.Buffer

		code := runSystemProbeWithCollector(
			[]string{"--json"}, &stdout, &stderr, adverseFail,
		)

		if code != 1 || stderr.Len() != 0 {
			t.Fatalf("code=%d stderr=%q", code, stderr.String())
		}

		var result report.Envelope[systemPayload]
		if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
			t.Fatal(err)
		}

		if len(result.Issues) != 1 || result.Issues[0].Message != adverseErrMsg {
			t.Fatalf("JSON issue message altered: %+v", result.Issues)
		}
	})

	t.Run("adverse writer error diagnostic escaped", func(t *testing.T) {
		var stderr bytes.Buffer
		w := probeCustomErrorWriter{err: errors.New("broken\nline\x1b[31m\\pipe")}

		code := runSystemProbeWithCollector(
			nil, w, &stderr, ordinaryCollect,
		)

		if code != 1 {
			t.Fatalf("code=%d; want 1", code)
		}

		errOut := stderr.String()
		if strings.Contains(errOut, "\x1b") {
			t.Errorf("stderr leaked ESC: %q", errOut)
		}
		if lines := strings.Split(strings.TrimSuffix(errOut, "\n"), "\n"); len(lines) != 1 {
			t.Errorf("stderr injected extra lines (%d): %q", len(lines), errOut)
		}
		if !strings.Contains(errOut, "broken\\nline\\x1b[31m\\\\pipe") {
			t.Errorf("stderr missing escaped error: %q", errOut)
		}
	})

	t.Run("ordinary Unicode control preserved in text and JSON", func(t *testing.T) {
		var textOut, textErr bytes.Buffer
		if code := runSystemProbeWithCollector(nil, &textOut, &textErr, ordinaryCollect); code != 0 || textErr.Len() != 0 {
			t.Fatalf("text code=%d stderr=%q", code, textErr.String())
		}
		if !strings.Contains(textOut.String(), "Hostname:     node-Ω日本\n") {
			t.Errorf("ordinary Unicode altered in text:\n%s", textOut.String())
		}

		var jsonOut, jsonErr bytes.Buffer
		if code := runSystemProbeWithCollector([]string{"--json"}, &jsonOut, &jsonErr, ordinaryCollect); code != 0 || jsonErr.Len() != 0 {
			t.Fatalf("json code=%d stderr=%q", code, jsonErr.String())
		}
		var result report.Envelope[systemPayload]
		if err := json.Unmarshal(jsonOut.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Data == nil || result.Data.Hostname != "node-Ω日本" {
			t.Fatalf("ordinary Unicode altered in JSON: %+v", result.Data)
		}
	})
}

func TestC01SystemProbeHelpWriterErrors(t *testing.T) {
	neverCollect := func() (platform.SystemInfo, error) {
		t.Error("collector must not be invoked")
		return platform.SystemInfo{}, errors.New("unexpected call")
	}

	for _, flag := range []string{"--help", "-h"} {
		t.Run("help writer failure "+flag, func(t *testing.T) {
			var stderr bytes.Buffer
			w := probeCustomErrorWriter{err: errors.New("pipe\nclosed\x1b[31m\\eof")}

			code := runSystemProbeWithCollector(
				[]string{flag}, w, &stderr, neverCollect,
			)

			if code != 1 {
				t.Fatalf("code=%d; want 1", code)
			}

			errOut := stderr.String()
			if errOut == "" {
				t.Fatal("expected diagnostic on stderr")
			}
			if strings.Contains(errOut, "\x1b") {
				t.Errorf("stderr leaked ESC: %q", errOut)
			}
			if lines := strings.Split(strings.TrimSuffix(errOut, "\n"), "\n"); len(lines) != 1 {
				t.Errorf("stderr injected extra lines (%d): %q", len(lines), errOut)
			}
			if !strings.Contains(errOut, "pipe\\nclosed\\x1b[31m\\\\eof") {
				t.Errorf("stderr missing escaped error: %q", errOut)
			}
		})

		t.Run("help success "+flag, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := runSystemProbeWithCollector(
				[]string{flag}, &stdout, &stderr, neverCollect,
			)

			if code != 0 || stderr.Len() != 0 ||
				!strings.Contains(stdout.String(), "Usage: atk system-probe") {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
			}
		})
	}

	t.Run("syntax error retains exit 2", func(t *testing.T) {
		var stderr bytes.Buffer
		code := runSystemProbeWithCollector(
			[]string{"--invalid"}, probeFailingWriter{}, &stderr, neverCollect,
		)
		if code != 2 || !strings.Contains(stderr.String(), "invalid") {
			t.Fatalf("code=%d stderr=%q", code, stderr.String())
		}
	})
}
