package platform

import "testing"

func TestParseLinuxUptime(t *testing.T) {
	valid := []struct {
		name string
		data string
		want uint64
	}{
		{
			"ordinary_proc_uptime",
			"1876600.06 5000000.12\n",
			1876600060000000,
		},
		{
			"zero_uptime",
			"0.00 0.00\n",
			0,
		},
		{
			"whole_seconds",
			"123 456.00\n",
			123000000000,
		},
		{
			"one_fractional_digit",
			"1.2 0.00\n",
			1200000000,
		},
		{
			"hundredth_of_second",
			"0.01 0.00\n",
			10000000,
		},
		{
			"nanosecond_precision",
			"0.000000001 0.00\n",
			1,
		},
		{
			"whitespace_variation",
			"\t12.34\t56.78 \n",
			12340000000,
		},
		{
			"no_final_newline",
			"10.25 20.00",
			10250000000,
		},
		{
			"aggregate_idle_exceeds_uptime",
			"10.00 40.00\n",
			10000000000,
		},
		{
			"maximum_nanoseconds",
			"18446744073.709551615 0.00\n",
			^uint64(0),
		},
	}

	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseLinuxUptime([]byte(tc.data))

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
		{"missing_idle_field", "12.34"},
		{"extra_field", "12.34 56.78 90.12"},
		{"nonnumeric_seconds", "abc.12 0.00"},
		{"negative_seconds", "-1.00 0.00"},
		{"explicit_positive_sign", "+1.00 0.00"},
		{"missing_whole_seconds", ".12 0.00"},
		{"missing_fraction", "12. 0.00"},
		{"multiple_decimal_points", "12.3.4 0.00"},
		{"nonnumeric_fraction", "12.ab 0.00"},
		{"signed_fraction", "12.-1 0.00"},
		{"scientific_notation", "1e3 0.00"},
		{"excess_fractional_precision", "0.0000000001 0.00"},
		{"seconds_parse_overflow", "18446744073709551616 0.00"},
		{"seconds_conversion_overflow", "18446744074 0.00"},
		{"fraction_addition_overflow", "18446744073.709551616 0.00"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseLinuxUptime([]byte(tc.data))

			if err == nil {
				t.Fatal("expected parser failure")
			}

			if got != 0 {
				t.Fatalf("unexpected partial result: %d", got)
			}
		})
	}
}
