package platform

import (
	"fmt"
	"strings"
	"testing"
)

func linuxStatFixture(pid, name, state, parent, start string) string {
	fields := []string{state, parent}

	for len(fields) < 19 {
		fields = append(fields, "0")
	}

	fields = append(fields, start, "0", "0")

	return fmt.Sprintf(
		"%s (%s) %s\n",
		pid,
		name,
		strings.Join(fields, " "),
	)
}

func TestParseLinuxProcessStat(t *testing.T) {
	valid := []struct {
		name   string
		record string
		want   linuxProcessStat
	}{
		{
			"ordinary_process",
			linuxStatFixture("42", "bash", "S", "10", "12345"),
			linuxProcessStat{42, "bash", 10, 12345},
		},
		{
			"name_with_spaces",
			linuxStatFixture("42", "test process", "R", "10", "12345"),
			linuxProcessStat{42, "test process", 10, 12345},
		},
		{
			"name_with_parentheses",
			linuxStatFixture("42", "test (a) b)", "S", "10", "12345"),
			linuxProcessStat{42, "test (a) b)", 10, 12345},
		},
		{
			"name_with_newline",
			linuxStatFixture("42", "test\nname", "S", "10", "12345"),
			linuxProcessStat{42, "test\nname", 10, 12345},
		},
		{
			"empty_name",
			linuxStatFixture("42", "", "S", "10", "12345"),
			linuxProcessStat{42, "", 10, 12345},
		},
		{
			"legitimate_zero_values",
			linuxStatFixture("1", "systemd", "S", "0", "0"),
			linuxProcessStat{1, "systemd", 0, 0},
		},
		{
			"zombie_metadata",
			linuxStatFixture("42", "fixture", "Z", "10", "12345"),
			linuxProcessStat{42, "fixture", 10, 12345},
		},
		{
			"maximum_start_ticks",
			linuxStatFixture("42", "fixture", "S", "10", "18446744073709551615"),
			linuxProcessStat{42, "fixture", 10, ^uint64(0)},
		},
	}

	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseLinuxProcessStat([]byte(tc.record))
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %+v; want %+v", got, tc.want)
			}
		})
	}

	invalid := []struct {
		name   string
		record string
	}{
		{"empty_record", ""},
		{"missing_delimiters", "42 bash S 10"},
		{"missing_closing_delimiter", "42 (bash S 10"},
		{"invalid_pid", linuxStatFixture("abc", "bash", "S", "10", "1")},
		{"zero_pid", linuxStatFixture("0", "bash", "S", "10", "1")},
		{"negative_pid", linuxStatFixture("-1", "bash", "S", "10", "1")},
		{"truncated_record", "42 (bash) S 10"},
		{"invalid_state", linuxStatFixture("42", "bash", "SS", "10", "1")},
		{"invalid_parent", linuxStatFixture("42", "bash", "S", "abc", "1")},
		{"negative_parent", linuxStatFixture("42", "bash", "S", "-1", "1")},
		{"invalid_start_ticks", linuxStatFixture("42", "bash", "S", "10", "abc")},
		{"negative_start_ticks", linuxStatFixture("42", "bash", "S", "10", "-1")},
		{"overflow_start_ticks", linuxStatFixture("42", "bash", "S", "10", "18446744073709551616")},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseLinuxProcessStat([]byte(tc.record))
			if err == nil {
				t.Fatal("expected parser failure")
			}
			if got != (linuxProcessStat{}) {
				t.Fatalf("unexpected partial result: %+v", got)
			}
		})
	}
}
