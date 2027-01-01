package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestProcessProbeDispatch(t *testing.T) {
	cases := []struct {
		name           string
		args           []string
		exit           int
		stdoutContains string
		stderrContains string
	}{
		{
			name:           "main_help",
			args:           []string{"help"},
			stdoutContains: "process-probe",
		},
		{
			name:           "long_command_help",
			args:           []string{"process-probe", "--help"},
			stdoutContains: "Usage: atk process-probe",
		},
		{
			name:           "short_command_help",
			args:           []string{"process-probe", "-h"},
			stdoutContains: "Usage: atk process-probe",
		},
		{
			name:           "missing_pid",
			args:           []string{"process-probe"},
			exit:           2,
			stderrContains: "--pid is required",
		},
		{
			name:           "invalid_pid",
			args:           []string{"process-probe", "--pid", "0"},
			exit:           2,
			stderrContains: "PID must be between",
		},
		{
			name: "invalid_option",
			args: []string{
				"process-probe", "--pid", "1234", "--unknown",
			},
			exit:           2,
			stderrContains: "invalid process-probe arguments",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			exit := run(tc.args, &stdout, &stderr)

			if exit != tc.exit {
				t.Fatalf(
					"exit = %d; want %d; stdout=%q stderr=%q",
					exit, tc.exit,
					stdout.String(), stderr.String(),
				)
			}

			if tc.stdoutContains == "" {
				if stdout.Len() != 0 {
					t.Fatalf(
						"unexpected stdout: %q",
						stdout.String(),
					)
				}
			} else if !strings.Contains(
				stdout.String(), tc.stdoutContains,
			) {
				t.Fatalf(
					"stdout missing %q: %q",
					tc.stdoutContains, stdout.String(),
				)
			}

			if tc.stderrContains == "" {
				if stderr.Len() != 0 {
					t.Fatalf(
						"unexpected stderr: %q",
						stderr.String(),
					)
				}
			} else if !strings.Contains(
				stderr.String(), tc.stderrContains,
			) {
				t.Fatalf(
					"stderr missing %q: %q",
					tc.stderrContains, stderr.String(),
				)
			}
		})
	}
}
