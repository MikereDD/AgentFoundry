package main

import (
	"reflect"
	"testing"
	"time"
)

func TestSessionHealthArgsValid(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		pid        int
		paths      []string
		interval   time.Duration
		jsonOutput bool
		help       bool
	}{
		{
			"single_observation",
			[]string{"--pid", "1234"},
			1234, []string{}, 0, false, false,
		},
		{
			"minimum_pid",
			[]string{"--pid", "1"},
			1, []string{}, 0, false, false,
		},
		{
			"maximum_pid",
			[]string{"--pid", "2147483647"},
			2147483647, []string{}, 0, false, false,
		},
		{
			"leading_zero_pid",
			[]string{"--pid", "00123"},
			123, []string{}, 0, false, false,
		},
		{
			"json_output",
			[]string{"--pid", "1234", "--json"},
			1234, []string{}, 0, true, false,
		},
		{
			"json_before_pid",
			[]string{"--json", "--pid", "1234"},
			1234, []string{}, 0, true, false,
		},
		{
			"single_activity_path",
			[]string{"--pid", "1234", "--activity-path", "reviewer.log"},
			1234, []string{"reviewer.log"}, 0, false, false,
		},
		{
			"multiple_activity_paths",
			[]string{
				"--activity-path", "reviewer.log",
				"--pid", "1234",
				"--activity-path", "evidence.json",
			},
			1234, []string{"reviewer.log", "evidence.json"},
			0, false, false,
		},
		{
			"minimum_interval",
			[]string{"--pid", "1234", "--interval", "1s"},
			1234, []string{}, time.Second, false, false,
		},
		{
			"maximum_interval",
			[]string{"--interval", "60s", "--pid", "1234"},
			1234, []string{}, time.Minute, false, false,
		},
		{
			"leading_zero_interval",
			[]string{"--pid", "1234", "--interval", "05s"},
			1234, []string{}, 5 * time.Second, false, false,
		},
		{
			"all_options",
			[]string{
				"--json",
				"--activity-path", "reviewer.log",
				"--interval", "5s",
				"--pid", "1234",
				"--activity-path", "evidence.json",
			},
			1234, []string{"reviewer.log", "evidence.json"},
			5 * time.Second, true, false,
		},
		{
			"windows_path",
			[]string{
				"--pid", "1234",
				"--activity-path", `G:\logs\reviewer log.txt`,
			},
			1234, []string{`G:\logs\reviewer log.txt`},
			0, false, false,
		},
		{
			"unicode_path",
			[]string{
				"--pid", "1234",
				"--activity-path", "evidence-\u03a9.log",
			},
			1234, []string{"evidence-\u03a9.log"},
			0, false, false,
		},
		{
			"path_whitespace_preserved",
			[]string{
				"--pid", "1234",
				"--activity-path", " reviewer.log ",
			},
			1234, []string{" reviewer.log "},
			0, false, false,
		},
		{
			"case_distinct_paths",
			[]string{
				"--pid", "1234",
				"--activity-path", "reviewer.log",
				"--activity-path", "Reviewer.log",
			},
			1234, []string{"reviewer.log", "Reviewer.log"},
			0, false, false,
		},
		{
			"explicit_hyphen_path",
			[]string{
				"--pid", "1234",
				"--activity-path", "./-reviewer.log",
			},
			1234, []string{"./-reviewer.log"},
			0, false, false,
		},
		{
			"long_help",
			[]string{"--help"},
			0, nil, 0, false, true,
		},
		{
			"short_help",
			[]string{"-h"},
			0, nil, 0, false, true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSessionHealthArgs(tc.args)

			if err != nil {
				t.Fatal(err)
			}

			if got.request.PID != tc.pid ||
				!reflect.DeepEqual(
					got.request.ActivityPaths, tc.paths,
				) ||
				got.interval != tc.interval ||
				got.jsonOutput != tc.jsonOutput ||
				got.help != tc.help {
				t.Fatalf("unexpected options: %+v", got)
			}
		})
	}
}

func TestSessionHealthArgsInvalid(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"empty_arguments", nil},
		{"missing_pid", []string{"--json"}},
		{"missing_pid_value", []string{"--pid"}},
		{"empty_pid", []string{"--pid", ""}},
		{"zero_pid", []string{"--pid", "0"}},
		{"negative_pid", []string{"--pid", "-1"}},
		{"signed_pid", []string{"--pid", "+1"}},
		{"fractional_pid", []string{"--pid", "1.5"}},
		{"hexadecimal_pid", []string{"--pid", "0xff"}},
		{"alphabetic_pid", []string{"--pid", "abc"}},
		{"whitespace_pid", []string{"--pid", " 1234"}},
		{"unicode_pid", []string{"--pid", "\u0661"}},
		{"pid_above_limit", []string{"--pid", "2147483648"}},
		{"pid_overflow", []string{"--pid", "999999999999999999999"}},
		{"duplicate_pid", []string{"--pid", "1", "--pid", "2"}},
		{"duplicate_json", []string{"--pid", "1", "--json", "--json"}},
		{"unknown_option", []string{"--pid", "1", "--unknown"}},
		{"positional_argument", []string{"--pid", "1", "extra"}},
		{"equals_syntax", []string{"--pid=1"}},
		{"mixed_long_help", []string{"--pid", "1", "--help"}},
		{"mixed_short_help", []string{"-h", "--pid", "1"}},
		{"duplicate_help", []string{"--help", "--help"}},
		{"missing_path", []string{"--pid", "1", "--activity-path"}},
		{"empty_path", []string{"--pid", "1", "--activity-path", ""}},
		{"whitespace_path", []string{"--pid", "1", "--activity-path", " \t"}},
		{"nul_path", []string{"--pid", "1", "--activity-path", "a\x00b"}},
		{"hyphen_path", []string{"--pid", "1", "--activity-path", "-log"}},
		{"option_as_path", []string{"--pid", "1", "--activity-path", "--json"}},
		{
			"duplicate_path",
			[]string{
				"--pid", "1",
				"--activity-path", "a.log",
				"--activity-path", "a.log",
			},
		},
		{"missing_interval", []string{"--pid", "1", "--interval"}},
		{"empty_interval", []string{"--pid", "1", "--interval", ""}},
		{"zero_interval", []string{"--pid", "1", "--interval", "0s"}},
		{"negative_interval", []string{"--pid", "1", "--interval", "-1s"}},
		{"signed_interval", []string{"--pid", "1", "--interval", "+1s"}},
		{"above_interval_limit", []string{"--pid", "1", "--interval", "61s"}},
		{"interval_overflow", []string{"--pid", "1", "--interval", "999999s"}},
		{"fractional_interval", []string{"--pid", "1", "--interval", "1.5s"}},
		{"millisecond_interval", []string{"--pid", "1", "--interval", "500ms"}},
		{"minute_interval", []string{"--pid", "1", "--interval", "1m"}},
		{"unitless_interval", []string{"--pid", "1", "--interval", "5"}},
		{"uppercase_unit", []string{"--pid", "1", "--interval", "5S"}},
		{"whitespace_interval", []string{"--pid", "1", "--interval", " 5s"}},
		{"unicode_interval", []string{"--pid", "1", "--interval", "\u0661s"}},
		{"missing_interval_number", []string{"--pid", "1", "--interval", "s"}},
		{"compound_interval", []string{"--pid", "1", "--interval", "1m0s"}},
		{
			"duplicate_interval",
			[]string{
				"--pid", "1",
				"--interval", "1s",
				"--interval", "2s",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseSessionHealthArgs(tc.args)

			if err == nil {
				t.Fatal("invalid arguments accepted")
			}

			if err.Error() == "" {
				t.Fatal("empty argument error")
			}
		})
	}
}

func TestSessionHealthArgsContract(t *testing.T) {
	t.Run("input_preservation", func(t *testing.T) {
		args := []string{
			"--pid", "1234",
			"--activity-path", "reviewer.log",
			"--interval", "5s",
			"--json",
		}

		before := append([]string(nil), args...)

		if _, err := parseSessionHealthArgs(args); err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(args, before) {
			t.Fatal("input arguments modified")
		}
	})

	t.Run("deterministic_result", func(t *testing.T) {
		args := []string{
			"--pid", "1234",
			"--activity-path", "reviewer.log",
			"--interval", "5s",
		}

		first, err := parseSessionHealthArgs(args)
		if err != nil {
			t.Fatal(err)
		}

		second, err := parseSessionHealthArgs(args)
		if err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(first, second) {
			t.Fatal("identical arguments produced different options")
		}
	})

	t.Run("independent_results", func(t *testing.T) {
		args := []string{
			"--pid", "1234",
			"--activity-path", "reviewer.log",
		}

		first, err := parseSessionHealthArgs(args)
		if err != nil {
			t.Fatal(err)
		}

		second, err := parseSessionHealthArgs(args)
		if err != nil {
			t.Fatal(err)
		}

		first.request.ActivityPaths[0] = "changed.log"

		if second.request.ActivityPaths[0] != "reviewer.log" ||
			args[3] != "reviewer.log" {
			t.Fatal("parser results share mutable storage")
		}
	})
}
