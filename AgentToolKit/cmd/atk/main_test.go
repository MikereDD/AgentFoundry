package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{"no arguments", nil, 0, "Usage:", ""},
		{"version", []string{"version"}, 0, "AgentToolKit 0.1", ""},
		{"version flag", []string{"--version"}, 0, "AgentToolKit 0.1", ""},
		{"help", []string{"help"}, 0, "Usage:", ""},
		{"help flag", []string{"--help"}, 0, "Usage:", ""},
		{"short help", []string{"-h"}, 0, "Usage:", ""},
		{"unknown command", []string{"invalid-command"}, 2, "", "unknown command"},
		{"extra arguments", []string{"version", "extra"}, 2, "", "unexpected arguments"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := run(tt.args, &stdout, &stderr)

			if code != tt.wantCode {
				t.Errorf("exit code = %d; want %d", code, tt.wantCode)
			}

			checkOutput(t, "stdout", stdout.String(), tt.wantOut)
			checkOutput(t, "stderr", stderr.String(), tt.wantErr)
		})
	}
}

func checkOutput(t *testing.T, stream, got, want string) {
	t.Helper()

	if want == "" {
		if got != "" {
			t.Errorf("%s = %q; expected empty output", stream, got)
		}
		return
	}

	if !strings.Contains(got, want) {
		t.Errorf("%s = %q; expected %q", stream, got, want)
	}
}

func TestSessionHealthDispatch(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{
			"global_help",
			[]string{"help"},
			0, "session-health", "",
		},
		{
			"default_help",
			nil,
			0, "session-health", "",
		},
		{
			"command_help",
			[]string{"session-health", "--help"},
			0, "Usage: atk session-health", "",
		},
		{
			"short_help",
			[]string{"session-health", "-h"},
			0, "Usage: atk session-health", "",
		},
		{
			"missing_pid",
			[]string{"session-health"},
			2, "", "Error:",
		},
		{
			"invalid_pid",
			[]string{"session-health", "--pid", "0"},
			2, "", "Error:",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			got := run(tc.args, &stdout, &stderr)

			if got != tc.wantCode {
				t.Fatalf(
					"exit: got %d, want %d",
					got, tc.wantCode,
				)
			}

			checkOutput(t, "stdout", stdout.String(), tc.wantOut)
			checkOutput(t, "stderr", stderr.String(), tc.wantErr)

			if strings.Contains(stderr.String(), "unknown command") {
				t.Fatal("session-health was not dispatched")
			}
		})
	}
}

type failingAfterNWrites struct {
	allow int
	count int
	err   error
}

func (w *failingAfterNWrites) Write(p []byte) (int, error) {
	if w.count >= w.allow {
		return 0, w.err
	}
	w.count++
	return len(p), nil
}

func TestC01InformationalOutputWriterErrors(t *testing.T) {
	adverseErr := errors.New("pipe\nclosed\x1b[31m\\eof")

	cases := []struct {
		name           string
		args           []string
		expectErrorMsg bool
	}{
		{"default help", nil, true},
		{"help command", []string{"help"}, true},
		{"help flag", []string{"--help"}, true},
		{"short help", []string{"-h"}, true},
		{"version command", []string{"version"}, true},
		{"version flag", []string{"--version"}, true},
		{"system-probe help", []string{"system-probe", "--help"}, true},
		{"system-probe short help", []string{"system-probe", "-h"}, true},
		{"process-probe help control", []string{"process-probe", "--help"}, true},
		{"session-health help control", []string{"session-health", "--help"}, true},
		{"telemetry help control", []string{"telemetry", "--help"}, false},
	}

	for _, tc := range cases {
		t.Run("writer failure "+tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			w := &failingAfterNWrites{allow: 0, err: adverseErr}

			code := run(tc.args, w, &stderr)

			if code != 1 {
				t.Fatalf("code = %d; want 1", code)
			}

			errOut := stderr.String()
			if errOut == "" || !strings.Contains(errOut, "Error:") {
				t.Fatalf("expected Error diagnostic on stderr, got %q", errOut)
			}
			if strings.Contains(errOut, "\x1b") {
				t.Errorf("stderr leaked ESC: %q", errOut)
			}
			if lines := strings.Split(strings.TrimSuffix(errOut, "\n"), "\n"); len(lines) != 1 {
				t.Errorf("stderr injected extra lines (%d): %q", len(lines), errOut)
			}
			if tc.expectErrorMsg && !strings.Contains(errOut, "pipe\\nclosed\\x1b[31m\\\\eof") {
				t.Errorf("stderr missing escaped error: %q", errOut)
			}
		})
	}

	t.Run("syntax errors retain exit 2 with failing stdout", func(t *testing.T) {
		syntaxCases := []struct {
			name    string
			args    []string
			wantErr string
		}{
			{"unknown command", []string{"invalid-command"}, "unknown command"},
			{"version extra arg", []string{"version", "extra"}, "unexpected arguments"},
		}
		for _, tc := range syntaxCases {
			var stderr bytes.Buffer
			w := &failingAfterNWrites{allow: 0, err: adverseErr}

			code := run(tc.args, w, &stderr)
			if code != 2 || !strings.Contains(stderr.String(), tc.wantErr) {
				t.Errorf("%s: code=%d stderr=%q", tc.name, code, stderr.String())
			}
		}
	})
}
