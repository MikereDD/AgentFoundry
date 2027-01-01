package platform

import (
	"testing"
)

func TestParseLinuxBootTime(t *testing.T) {
	valid := []struct {
		name string
		data string
		want int64
	}{
		{
			"ordinary_proc_stat",
			"cpu 1 2 3 4\nintr 100\nbtime 1796686537\nprocesses 200\n",
			1796686537,
		},
		{
			"standalone_record",
			"btime 1796686537\n",
			1796686537,
		},
		{
			"whitespace_variation",
			"\n\tbtime\t1796686537 \n\n",
			1796686537,
		},
		{
			"no_final_newline",
			"btime 1796686537",
			1796686537,
		},
		{
			"unix_epoch",
			"btime 0\n",
			0,
		},
		{
			"maximum_timestamp",
			"btime 9223372036854775807\n",
			9223372036854775807,
		},
		{
			"unrelated_similar_fields",
			"btime_extra 123\nother_btime 456\nbtime 789\n",
			789,
		},
	}

	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseLinuxBootTime([]byte(tc.data))
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %d; want %d", got, tc.want)
			}
		})
	}

	invalid := []struct {
		name string
		data string
	}{
		{"empty_input", ""},
		{"missing_btime", "cpu 1 2 3 4\n"},
		{"similar_field_only", "btime_extra 123\n"},
		{"missing_value", "btime\n"},
		{"extra_value", "btime 123 456\n"},
		{"nonnumeric_value", "btime abc\n"},
		{"negative_value", "btime -1\n"},
		{"explicit_positive_sign", "btime +123\n"},
		{"fractional_value", "btime 123.45\n"},
		{"overflow_value", "btime 9223372036854775808\n"},
		{"duplicate_record", "btime 123\nbtime 123\n"},
		{"conflicting_record", "btime 123\nbtime 456\n"},
		{"malformed_duplicate", "btime 123\nbtime\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseLinuxBootTime([]byte(tc.data))

			if err == nil {
				t.Fatal("expected parser failure")
			}

			if got != 0 {
				t.Fatalf("unexpected partial result: %d", got)
			}
		})
	}
}
