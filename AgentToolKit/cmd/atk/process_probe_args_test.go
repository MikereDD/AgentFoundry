package main

import "testing"

func TestProcessProbeArguments(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		want    processProbeOptions
		invalid bool
	}{
		{
			name: "pid_only",
			args: []string{"--pid", "1234"},
			want: processProbeOptions{pid: 1234},
		},
		{
			name: "pid_then_json",
			args: []string{"--pid", "1234", "--json"},
			want: processProbeOptions{pid: 1234, jsonOutput: true},
		},
		{
			name: "json_then_pid",
			args: []string{"--json", "--pid", "1234"},
			want: processProbeOptions{pid: 1234, jsonOutput: true},
		},
		{
			name: "minimum_pid",
			args: []string{"--pid", "1"},
			want: processProbeOptions{pid: 1},
		},
		{
			name: "maximum_pid",
			args: []string{"--pid", "2147483647"},
			want: processProbeOptions{pid: 2147483647},
		},
		{
			name: "leading_zeroes",
			args: []string{"--pid", "00042"},
			want: processProbeOptions{pid: 42},
		},
		{
			name: "long_help",
			args: []string{"--help"},
			want: processProbeOptions{help: true},
		},
		{
			name: "short_help",
			args: []string{"-h"},
			want: processProbeOptions{help: true},
		},
		{
			name:    "no_arguments",
			invalid: true,
		},
		{
			name:    "json_without_pid",
			args:    []string{"--json"},
			invalid: true,
		},
		{
			name:    "missing_pid_value",
			args:    []string{"--pid"},
			invalid: true,
		},
		{
			name:    "empty_pid",
			args:    []string{"--pid", ""},
			invalid: true,
		},
		{
			name:    "zero_pid",
			args:    []string{"--pid", "0"},
			invalid: true,
		},
		{
			name:    "negative_pid",
			args:    []string{"--pid", "-1"},
			invalid: true,
		},
		{
			name:    "positive_sign",
			args:    []string{"--pid", "+1"},
			invalid: true,
		},
		{
			name:    "overflow_pid",
			args:    []string{"--pid", "2147483648"},
			invalid: true,
		},
		{
			name:    "large_overflow",
			args:    []string{"--pid", "999999999999999999999999"},
			invalid: true,
		},
		{
			name:    "fractional_pid",
			args:    []string{"--pid", "1.5"},
			invalid: true,
		},
		{
			name:    "hexadecimal_pid",
			args:    []string{"--pid", "0x10"},
			invalid: true,
		},
		{
			name:    "whitespace_pid",
			args:    []string{"--pid", " 42 "},
			invalid: true,
		},
		{
			name:    "non_ascii_digits",
			args:    []string{"--pid", "\u0661\u0662"},
			invalid: true,
		},
		{
			name:    "duplicate_pid",
			args:    []string{"--pid", "1", "--pid", "2"},
			invalid: true,
		},
		{
			name:    "duplicate_json",
			args:    []string{"--pid", "1", "--json", "--json"},
			invalid: true,
		},
		{
			name:    "unknown_option",
			args:    []string{"--pid", "1", "--unknown"},
			invalid: true,
		},
		{
			name:    "positional_pid",
			args:    []string{"1234"},
			invalid: true,
		},
		{
			name:    "help_with_arguments",
			args:    []string{"--help", "--pid", "1"},
			invalid: true,
		},
		{
			name:    "option_as_pid_value",
			args:    []string{"--pid", "--json"},
			invalid: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseProcessProbeArgs(tc.args)

			if tc.invalid {
				if err == nil {
					t.Fatal("invalid arguments accepted")
				}
				return
			}

			if err != nil {
				t.Fatalf("valid arguments rejected: %v", err)
			}

			if got != tc.want {
				t.Fatalf("options = %+v; want %+v", got, tc.want)
			}
		})
	}
}
