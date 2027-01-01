package session

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
	"time"
)

func comparisonPtr[T any](value T) *T {
	return &value
}

func comparisonFixtures() (ActivityObservation, ActivityObservation) {
	stamp := time.Date(
		2026, 12, 29, 18, 0, 0, 0, time.UTC,
	)

	earlier := ActivityObservation{
		Path:       "reviewer.log",
		ObservedAt: comparisonPtr(stamp),
		Provenance: ProvenanceObserved,
		Exists:     comparisonPtr(true),
		SizeBytes:  comparisonPtr(int64(4096)),
		ModifiedAt: comparisonPtr(stamp.Add(-time.Minute)),
	}

	later := ActivityObservation{
		Path:       earlier.Path,
		ObservedAt: comparisonPtr(stamp.Add(30 * time.Second)),
		Provenance: ProvenanceObserved,
		Exists:     comparisonPtr(true),
		SizeBytes:  comparisonPtr(int64(4096)),
		ModifiedAt: comparisonPtr(stamp.Add(-time.Minute)),
	}

	return earlier, later
}

func requireComparisonValue[T comparable](
	t *testing.T,
	name string,
	got, want *T,
) {
	t.Helper()

	if got == nil || want == nil {
		if got != nil || want != nil {
			t.Fatalf("%s: unexpected availability", name)
		}
		return
	}

	if *got != *want {
		t.Fatalf("%s: got %v, want %v", name, *got, *want)
	}
}

func TestActivityComparisonMetadata(t *testing.T) {
	tests := []struct {
		name        string
		modify      func(*ActivityObservation, *ActivityObservation)
		delta       *int64
		timeChanged *bool
		changed     *bool
		issues      int
	}{
		{
			"unchanged",
			func(a, b *ActivityObservation) {},
			comparisonPtr(int64(0)),
			comparisonPtr(false),
			comparisonPtr(false),
			0,
		},
		{
			"size_increased",
			func(a, b *ActivityObservation) {
				b.SizeBytes = comparisonPtr(int64(6144))
			},
			comparisonPtr(int64(2048)),
			comparisonPtr(false),
			comparisonPtr(true),
			0,
		},
		{
			"size_decreased",
			func(a, b *ActivityObservation) {
				b.SizeBytes = comparisonPtr(int64(1024))
			},
			comparisonPtr(int64(-3072)),
			comparisonPtr(false),
			comparisonPtr(true),
			0,
		},
		{
			"timestamp_advanced",
			func(a, b *ActivityObservation) {
				b.ModifiedAt = comparisonPtr(
					b.ModifiedAt.Add(time.Second),
				)
			},
			comparisonPtr(int64(0)),
			comparisonPtr(true),
			comparisonPtr(true),
			0,
		},
		{
			"timestamp_moved_backward",
			func(a, b *ActivityObservation) {
				b.ModifiedAt = comparisonPtr(
					b.ModifiedAt.Add(-time.Second),
				)
			},
			comparisonPtr(int64(0)),
			comparisonPtr(true),
			comparisonPtr(true),
			0,
		},
		{
			"both_changed",
			func(a, b *ActivityObservation) {
				b.SizeBytes = comparisonPtr(int64(8192))
				b.ModifiedAt = comparisonPtr(
					b.ModifiedAt.Add(time.Second),
				)
			},
			comparisonPtr(int64(4096)),
			comparisonPtr(true),
			comparisonPtr(true),
			0,
		},
		{
			"size_changed_timestamp_unavailable",
			func(a, b *ActivityObservation) {
				b.SizeBytes = comparisonPtr(int64(8192))
				b.ModifiedAt = nil
			},
			comparisonPtr(int64(4096)),
			nil,
			comparisonPtr(true),
			1,
		},
		{
			"size_unchanged_timestamp_unavailable",
			func(a, b *ActivityObservation) {
				b.ModifiedAt = nil
			},
			comparisonPtr(int64(0)),
			nil,
			nil,
			1,
		},
		{
			"size_unavailable_timestamp_changed",
			func(a, b *ActivityObservation) {
				a.SizeBytes = nil
				b.ModifiedAt = comparisonPtr(
					b.ModifiedAt.Add(time.Second),
				)
			},
			nil,
			comparisonPtr(true),
			comparisonPtr(true),
			1,
		},
		{
			"size_unavailable_timestamp_unchanged",
			func(a, b *ActivityObservation) {
				b.SizeBytes = nil
			},
			nil,
			comparisonPtr(false),
			nil,
			1,
		},
		{
			"both_fields_unavailable",
			func(a, b *ActivityObservation) {
				a.SizeBytes = nil
				b.ModifiedAt = nil
			},
			nil,
			nil,
			nil,
			2,
		},
		{
			"zero_timestamp_unavailable",
			func(a, b *ActivityObservation) {
				b.ModifiedAt = comparisonPtr(time.Time{})
			},
			comparisonPtr(int64(0)),
			nil,
			nil,
			1,
		},
		{
			"equivalent_timestamp_different_zone",
			func(a, b *ActivityObservation) {
				b.ModifiedAt = comparisonPtr(
					b.ModifiedAt.In(
						time.FixedZone("CST", -6*60*60),
					),
				)
			},
			comparisonPtr(int64(0)),
			comparisonPtr(false),
			comparisonPtr(false),
			0,
		},
		{
			"maximum_positive_delta",
			func(a, b *ActivityObservation) {
				a.SizeBytes = comparisonPtr(int64(0))
				b.SizeBytes = comparisonPtr(int64(math.MaxInt64))
			},
			comparisonPtr(int64(math.MaxInt64)),
			comparisonPtr(false),
			comparisonPtr(true),
			0,
		},
		{
			"maximum_negative_delta",
			func(a, b *ActivityObservation) {
				a.SizeBytes = comparisonPtr(int64(math.MaxInt64))
				b.SizeBytes = comparisonPtr(int64(0))
			},
			comparisonPtr(int64(-math.MaxInt64)),
			comparisonPtr(false),
			comparisonPtr(true),
			0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, b := comparisonFixtures()
			tc.modify(&a, &b)

			got := CompareActivity(a, b)

			if got.State != ActivityStillPresent ||
				got.Provenance != ProvenanceDerived {
				t.Fatal("incorrect comparison state or provenance")
			}

			requireComparisonValue(
				t, "size delta", got.SizeDeltaBytes, tc.delta,
			)

			requireComparisonValue(
				t, "timestamp changed",
				got.ModifiedAtChanged, tc.timeChanged,
			)

			requireComparisonValue(
				t, "metadata changed",
				got.MetadataChanged, tc.changed,
			)

			if got.Issues == nil || len(got.Issues) != tc.issues {
				t.Fatalf("unexpected issues: %+v", got.Issues)
			}

			expectedCodes := []string{}

			if tc.delta == nil {
				expectedCodes = append(
					expectedCodes, "size_comparison_unavailable",
				)
			}

			if tc.timeChanged == nil {
				expectedCodes = append(
					expectedCodes,
					"modification_time_comparison_unavailable",
				)
			}

			for i, code := range expectedCodes {
				if got.Issues[i].Code != code ||
					got.Issues[i].Source != "activity_comparison" ||
					got.Issues[i].Message == "" {
					t.Fatalf("incorrect issue: %+v", got.Issues[i])
				}
			}
		})
	}
}

func TestActivityComparisonPresence(t *testing.T) {
	tests := []struct {
		name    string
		before  bool
		after   bool
		state   ActivityComparisonState
		changed bool
	}{
		{"appeared", false, true, ActivityAppeared, true},
		{"disappeared", true, false, ActivityDisappeared, true},
		{"still_absent", false, false, ActivityStillAbsent, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, b := comparisonFixtures()

			a.Exists = comparisonPtr(tc.before)
			b.Exists = comparisonPtr(tc.after)

			if !tc.before {
				a.SizeBytes = nil
				a.ModifiedAt = nil
			}

			if !tc.after {
				b.SizeBytes = nil
				b.ModifiedAt = nil
			}

			got := CompareActivity(a, b)

			if got.State != tc.state ||
				got.Provenance != ProvenanceDerived {
				t.Fatal("incorrect presence transition")
			}

			requireComparisonValue(
				t, "metadata changed",
				got.MetadataChanged, comparisonPtr(tc.changed),
			)

			if got.SizeDeltaBytes != nil ||
				got.ModifiedAtChanged != nil {
				t.Fatal("presence transition invented metadata")
			}

			if got.Issues == nil || len(got.Issues) != 0 {
				t.Fatal("unexpected comparison issues")
			}
		})
	}
}

func TestActivityComparisonRejected(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*ActivityObservation, *ActivityObservation)
		state  ActivityComparisonState
		code   string
	}{
		{
			"different_paths",
			func(a, b *ActivityObservation) {
				b.Path = "other.log"
			},
			ActivityNotComparable, "path_mismatch",
		},
		{
			"different_path_case",
			func(a, b *ActivityObservation) {
				b.Path = "Reviewer.log"
			},
			ActivityNotComparable, "path_mismatch",
		},
		{
			"empty_paths",
			func(a, b *ActivityObservation) {
				a.Path = ""
				b.Path = ""
			},
			ActivityNotComparable, "path_mismatch",
		},
		{
			"earlier_timestamp_missing",
			func(a, b *ActivityObservation) {
				a.ObservedAt = nil
			},
			ActivityNotComparable, "observation_time_unavailable",
		},
		{
			"later_timestamp_missing",
			func(a, b *ActivityObservation) {
				b.ObservedAt = nil
			},
			ActivityNotComparable, "observation_time_unavailable",
		},
		{
			"zero_observation_timestamp",
			func(a, b *ActivityObservation) {
				b.ObservedAt = comparisonPtr(time.Time{})
			},
			ActivityNotComparable, "observation_time_unavailable",
		},
		{
			"equal_observation_timestamps",
			func(a, b *ActivityObservation) {
				b.ObservedAt = a.ObservedAt
			},
			ActivityNotComparable, "invalid_observation_order",
		},
		{
			"reversed_observation_timestamps",
			func(a, b *ActivityObservation) {
				b.ObservedAt = comparisonPtr(
					a.ObservedAt.Add(-time.Second),
				)
			},
			ActivityNotComparable, "invalid_observation_order",
		},
		{
			"earlier_existence_unknown",
			func(a, b *ActivityObservation) {
				a.Exists = nil
			},
			ActivityIndeterminate, "existence_unavailable",
		},
		{
			"later_existence_unknown",
			func(a, b *ActivityObservation) {
				b.Exists = nil
			},
			ActivityIndeterminate, "existence_unavailable",
		},
		{
			"unavailable_provenance",
			func(a, b *ActivityObservation) {
				a.Provenance = ProvenanceUnavailable
			},
			ActivityIndeterminate, "existence_unavailable",
		},
		{
			"derived_input_provenance",
			func(a, b *ActivityObservation) {
				b.Provenance = ProvenanceDerived
			},
			ActivityIndeterminate, "existence_unavailable",
		},
		{
			"unknown_input_provenance",
			func(a, b *ActivityObservation) {
				b.Provenance = Provenance("unknown")
			},
			ActivityIndeterminate, "existence_unavailable",
		},
		{
			"negative_earlier_size",
			func(a, b *ActivityObservation) {
				a.SizeBytes = comparisonPtr(int64(-1))
			},
			ActivityIndeterminate, "invalid_activity_metadata",
		},
		{
			"negative_later_size",
			func(a, b *ActivityObservation) {
				b.SizeBytes = comparisonPtr(int64(-1))
			},
			ActivityIndeterminate, "invalid_activity_metadata",
		},
		{
			"absent_with_size",
			func(a, b *ActivityObservation) {
				a.Exists = comparisonPtr(false)
				a.ModifiedAt = nil
			},
			ActivityIndeterminate, "invalid_activity_metadata",
		},
		{
			"absent_with_timestamp",
			func(a, b *ActivityObservation) {
				b.Exists = comparisonPtr(false)
				b.SizeBytes = nil
			},
			ActivityIndeterminate, "invalid_activity_metadata",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, b := comparisonFixtures()
			tc.modify(&a, &b)

			got := CompareActivity(a, b)

			if got.State != tc.state ||
				got.Provenance != ProvenanceUnavailable {
				t.Fatal("incorrect rejected comparison state")
			}

			if got.SizeDeltaBytes != nil ||
				got.ModifiedAtChanged != nil ||
				got.MetadataChanged != nil {
				t.Fatal("rejected comparison produced conclusions")
			}

			if len(got.Issues) != 1 ||
				got.Issues[0].Code != tc.code ||
				got.Issues[0].Source != "activity_comparison" ||
				got.Issues[0].Message == "" {
				t.Fatalf("incorrect rejection issues: %+v", got.Issues)
			}
		})
	}
}

func TestActivityComparisonContract(t *testing.T) {
	t.Run("input_preservation", func(t *testing.T) {
		a, b := comparisonFixtures()

		before, err := json.Marshal([]ActivityObservation{a, b})
		if err != nil {
			t.Fatal(err)
		}

		CompareActivity(a, b)

		after, err := json.Marshal([]ActivityObservation{a, b})
		if err != nil {
			t.Fatal(err)
		}

		if string(before) != string(after) {
			t.Fatal("comparison modified its inputs")
		}
	})

	t.Run("deterministic_result", func(t *testing.T) {
		a, b := comparisonFixtures()

		first := CompareActivity(a, b)
		second := CompareActivity(a, b)

		if !reflect.DeepEqual(first, second) {
			t.Fatal("comparison is not deterministic")
		}
	})

	t.Run("observation_timestamp_normalization", func(t *testing.T) {
		a, b := comparisonFixtures()

		zone := time.FixedZone("CST", -6*60*60)

		a.ObservedAt = comparisonPtr(a.ObservedAt.In(zone))
		b.ObservedAt = comparisonPtr(b.ObservedAt.In(zone))

		got := CompareActivity(a, b)

		if got.Path != a.Path ||
			got.EarlierObservedAt == nil ||
			got.LaterObservedAt == nil ||
			got.EarlierObservedAt.Location() != time.UTC ||
			got.LaterObservedAt.Location() != time.UTC ||
			!got.EarlierObservedAt.Equal(*a.ObservedAt) ||
			!got.LaterObservedAt.Equal(*b.ObservedAt) {
			t.Fatal("observation identity or timestamp lost")
		}
	})

	t.Run("JSON_zero_and_false", func(t *testing.T) {
		a, b := comparisonFixtures()

		encoded, err := json.Marshal(CompareActivity(a, b))
		if err != nil {
			t.Fatal(err)
		}

		var fields map[string]any

		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}

		if fields["size_delta_bytes"] != float64(0) ||
			fields["modified_at_changed"] != false ||
			fields["metadata_changed"] != false {
			t.Fatal("zero or false values were not preserved")
		}

		issues, ok := fields["issues"].([]any)

		if !ok || len(issues) != 0 {
			t.Fatal("empty issues array not preserved")
		}
	})

	t.Run("JSON_unavailable", func(t *testing.T) {
		a, b := comparisonFixtures()
		b.Exists = nil

		encoded, err := json.Marshal(CompareActivity(a, b))
		if err != nil {
			t.Fatal(err)
		}

		var fields map[string]any

		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}

		for _, name := range []string{
			"size_delta_bytes",
			"modified_at_changed",
			"metadata_changed",
		} {
			value, exists := fields[name]

			if !exists || value != nil {
				t.Fatalf("%s must be explicitly null", name)
			}
		}

		if fields["provenance"] != "unavailable" ||
			fields["state"] != "indeterminate" {
			t.Fatal("incorrect JSON comparison semantics")
		}
	})
}
