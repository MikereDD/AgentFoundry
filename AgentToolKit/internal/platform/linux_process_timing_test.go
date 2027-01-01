package platform

import (
	"encoding/json"
	"testing"
	"time"
)

func TestDeriveLinuxProcessTiming(t *testing.T) {
	const boot int64 = 1796686537
	const maxUnix int64 = 253402300799
	const maxUint uint64 = ^uint64(0)

	valid := []struct {
		name      string
		boot      int64
		start     uint64
		frequency uint64
		uptime    uint64
		wantSec   int64
		wantNS    int64
		wantMS    int64
	}{
		{
			"observed_arakiel_fixture",
			boot, 187660005, 100, 1876600060000000,
			1798563137, 50000000, 10,
		},
		{
			"whole_second_start",
			boot, 1000, 100, 15000000000,
			boot + 10, 0, 5000,
		},
		{
			"fractional_start",
			boot, 125, 100, 2000000000,
			boot + 1, 250000000, 750,
		},
		{
			"zero_elapsed",
			boot, 100, 100, 1000000000,
			boot + 1, 0, 0,
		},
		{
			"zero_start_ticks",
			boot, 0, 100, 1000000000,
			boot, 0, 1000,
		},
		{
			"unix_epoch",
			0, 0, 100, 0,
			0, 0, 0,
		},
		{
			"nonstandard_frequency",
			boot, 375, 250, 2000000000,
			boot + 1, 500000000, 500,
		},
		{
			"nonintegral_tick_duration",
			boot, 1, 3, 1000000000,
			boot, 333333333, 666,
		},
		{
			"submillisecond_elapsed",
			boot, 0, 100, 999999,
			boot, 0, 0,
		},
		{
			"full_width_fraction_conversion",
			boot, maxUint - 1, maxUint, 1000000000,
			boot, 999999999, 0,
		},
		{
			"maximum_start_offset",
			0, maxUint, 1000000000, maxUint,
			18446744073, 709551615, 0,
		},
		{
			"maximum_uptime",
			0, 0, 100, maxUint,
			0, 0, 18446744073709,
		},
		{
			"maximum_serializable_timestamp",
			maxUnix, 99, 100, 1000000000,
			maxUnix, 990000000, 10,
		},
	}

	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := deriveLinuxProcessTiming(
				tc.boot,
				tc.start,
				tc.frequency,
				tc.uptime,
			)

			if err != nil {
				t.Fatal(err)
			}

			want := time.Unix(tc.wantSec, tc.wantNS).UTC()

			if !got.StartedAt.Equal(want) {
				t.Fatalf("start got %v; want %v", got.StartedAt, want)
			}

			if got.StartedAt.Location() != time.UTC {
				t.Fatal("start timestamp must use UTC")
			}

			if got.ElapsedMS != tc.wantMS {
				t.Fatalf("elapsed got %d; want %d", got.ElapsedMS, tc.wantMS)
			}

			if _, err := json.Marshal(got.StartedAt); err != nil {
				t.Fatalf("timestamp cannot be serialized: %v", err)
			}
		})
	}

	invalid := []struct {
		name      string
		boot      int64
		start     uint64
		frequency uint64
		uptime    uint64
	}{
		{
			"zero_frequency",
			boot, 100, 0, 1000000000,
		},
		{
			"negative_boot_timestamp",
			-1, 0, 100, 0,
		},
		{
			"start_after_uptime",
			boot, 200, 100, 1000000000,
		},
		{
			"fractional_start_after_uptime",
			boot, 101, 100, 1000000000,
		},
		{
			"start_offset_overflow",
			boot, maxUint, 1, maxUint,
		},
		{
			"boot_timestamp_outside_range",
			maxUnix + 1, 0, 100, 0,
		},
		{
			"derived_timestamp_outside_range",
			maxUnix, 100, 100, 1000000000,
		},
		{
			"maximum_signed_boot_timestamp",
			9223372036854775807, 0, 100, 0,
		},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := deriveLinuxProcessTiming(
				tc.boot,
				tc.start,
				tc.frequency,
				tc.uptime,
			)

			if err == nil {
				t.Fatal("expected timing derivation failure")
			}

			if got != (linuxProcessTiming{}) {
				t.Fatalf("unexpected partial result: %+v", got)
			}
		})
	}
}
