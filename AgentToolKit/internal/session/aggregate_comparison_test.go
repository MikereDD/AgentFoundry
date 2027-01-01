package session

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func aggregateComparisonFixtures(
	t *testing.T,
) (Observation, Observation) {
	t.Helper()

	a := newAggregateFixture()
	b := newAggregateFixture()

	offset := 30 * time.Second

	b.now = b.now.Add(offset)
	b.system.ObservedAt = b.system.ObservedAt.Add(offset)
	b.process.ObservedAt = b.process.ObservedAt.Add(offset)
	b.process.ElapsedMS = comparisonPtr(
		*b.process.ElapsedMS + offset.Milliseconds(),
	)
	b.activity.ObservedAt = comparisonPtr(
		b.activity.ObservedAt.Add(offset),
	)

	return requireAggregateResult(t, a),
		requireAggregateResult(t, b)
}

func compareAggregateFixtures(
	earlier, later Observation,
) ObservationComparison {
	return CompareObservations(
		earlier,
		later,
		ComparisonContext{
			CommonExecutionContext: true,
		},
	)
}

func requireAggregateComparisonIssues(
	t *testing.T,
	got ObservationComparison,
	expected ...string,
) {
	t.Helper()

	if len(got.Issues) != len(expected) {
		t.Fatalf("unexpected issues: %+v", got.Issues)
	}

	for i, code := range expected {
		issue := got.Issues[i]

		if issue.Code != code ||
			issue.Source != "observation_comparison" ||
			issue.Message == "" {
			t.Fatalf("unexpected issue: %+v", issue)
		}
	}
}

func requireComparisonWithheld(
	t *testing.T,
	got ObservationComparison,
) {
	t.Helper()

	if got.Provenance != ProvenanceUnavailable ||
		got.Process != nil ||
		len(got.Activity) != 0 ||
		len(got.EarlierOnlyPaths) != 0 ||
		len(got.LaterOnlyPaths) != 0 {
		t.Fatalf("comparison was not withheld: %+v", got)
	}
}

func TestObservationComparisonContext(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*Observation, *Observation)
		state  ComparisonContextState
		code   string
	}{
		{
			"invalid_earlier_pid",
			func(a, b *Observation) {
				a.RequestedPID = 0
			},
			ContextUnverified,
			"invalid_requested_pid",
		},
		{
			"invalid_later_pid",
			func(a, b *Observation) {
				b.RequestedPID = -1
			},
			ContextUnverified,
			"invalid_requested_pid",
		},
		{
			"pid_above_limit",
			func(a, b *Observation) {
				b.RequestedPID = 2147483648
			},
			ContextUnverified,
			"invalid_requested_pid",
		},
		{
			"different_requested_pid",
			func(a, b *Observation) {
				b.RequestedPID++
			},
			ContextIncompatible,
			"requested_pid_mismatch",
		},
		{
			"missing_earlier_timestamp",
			func(a, b *Observation) {
				a.ObservedAt = time.Time{}
			},
			ContextUnverified,
			"observation_time_unavailable",
		},
		{
			"missing_later_timestamp",
			func(a, b *Observation) {
				b.ObservedAt = time.Time{}
			},
			ContextUnverified,
			"observation_time_unavailable",
		},
		{
			"equal_timestamps",
			func(a, b *Observation) {
				b.ObservedAt = a.ObservedAt
			},
			ContextUnverified,
			"invalid_observation_order",
		},
		{
			"reversed_timestamps",
			func(a, b *Observation) {
				b.ObservedAt = a.ObservedAt.Add(-time.Second)
			},
			ContextUnverified,
			"invalid_observation_order",
		},
		{
			"missing_earlier_system",
			func(a, b *Observation) {
				a.System = nil
			},
			ContextUnverified,
			"host_context_unavailable",
		},
		{
			"missing_later_system",
			func(a, b *Observation) {
				b.System = nil
			},
			ContextUnverified,
			"host_context_unavailable",
		},
		{
			"different_hostname",
			func(a, b *Observation) {
				b.System.Hostname = "other-host"
			},
			ContextIncompatible,
			"host_context_mismatch",
		},
		{
			"different_hostname_case",
			func(a, b *Observation) {
				b.System.Hostname = "TEST-HOST"
			},
			ContextIncompatible,
			"host_context_mismatch",
		},
		{
			"different_os",
			func(a, b *Observation) {
				b.System.OS = "linux"
			},
			ContextIncompatible,
			"host_context_mismatch",
		},
		{
			"different_architecture",
			func(a, b *Observation) {
				b.System.Architecture = "arm64"
			},
			ContextIncompatible,
			"host_context_mismatch",
		},
		{
			"missing_hostname",
			func(a, b *Observation) {
				b.System.Hostname = " "
			},
			ContextUnverified,
			"host_context_unavailable",
		},
		{
			"missing_os",
			func(a, b *Observation) {
				b.System.OS = ""
			},
			ContextUnverified,
			"host_context_unavailable",
		},
		{
			"missing_architecture",
			func(a, b *Observation) {
				b.System.Architecture = ""
			},
			ContextUnverified,
			"host_context_unavailable",
		},
		{
			"missing_system_timestamp",
			func(a, b *Observation) {
				b.System.ObservedAt = time.Time{}
			},
			ContextUnverified,
			"host_context_unavailable",
		},
		{
			"conflict_with_incomplete_metadata",
			func(a, b *Observation) {
				b.System.Hostname = ""
				b.System.OS = "linux"
			},
			ContextIncompatible,
			"host_context_mismatch",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, b := aggregateComparisonFixtures(t)
			tc.modify(&a, &b)

			got := compareAggregateFixtures(a, b)

			if got.Context != tc.state ||
				!got.CommonContextAsserted {
				t.Fatalf("unexpected context: %+v", got)
			}

			requireComparisonWithheld(t, got)
			requireAggregateComparisonIssues(t, got, tc.code)
		})
	}

	t.Run("compatible_without_assertion", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		got := CompareObservations(a, b, ComparisonContext{})

		if got.Context != ContextCompatible ||
			got.CommonContextAsserted {
			t.Fatal("metadata compatibility became context authority")
		}

		requireComparisonWithheld(t, got)

		requireAggregateComparisonIssues(
			t, got, "execution_context_unverified",
		)
	})
}

func TestObservationComparisonProcess(t *testing.T) {
	t.Run("matching_identity", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)
		got := compareAggregateFixtures(a, b)

		if got.Context != ContextCompatible ||
			got.Provenance != ProvenanceDerived ||
			got.Process == nil ||
			got.Process.State != ProcessIdentityMatched ||
			got.Process.IdentityMatched == nil ||
			!*got.Process.IdentityMatched ||
			len(got.Activity) != 2 {
			t.Fatalf("unexpected comparison: %+v", got)
		}

		requireAggregateComparisonIssues(t, got)
	})

	t.Run("changed_identity", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		b.Process.StartedAt = comparisonPtr(
			b.Process.StartedAt.Add(time.Minute),
		)

		got := compareAggregateFixtures(a, b)

		if got.Process == nil ||
			got.Process.State != ProcessIdentityChanged ||
			got.Process.IdentityMatched == nil ||
			*got.Process.IdentityMatched {
			t.Fatal("changed identity not reported")
		}

		requireAggregateComparisonIssues(t, got)
	})

	t.Run("confirmed_disappearance", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		b.Process.Exists = comparisonPtr(false)
		clearProcessComparisonMetadata(b.Process)

		got := compareAggregateFixtures(a, b)

		if got.Process == nil ||
			got.Process.State != ProcessDisappeared {
			t.Fatal("confirmed disappearance not preserved")
		}

		requireAggregateComparisonIssues(t, got)
	})

	t.Run("unknown_existence", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		b.Process.Exists = nil
		clearProcessComparisonMetadata(b.Process)

		got := compareAggregateFixtures(a, b)

		if got.Process == nil ||
			got.Process.State != ProcessIndeterminate ||
			got.Process.Provenance != ProvenanceUnavailable ||
			len(got.Process.Issues) == 0 ||
			len(got.Activity) != 2 {
			t.Fatal("unknown existence not isolated")
		}

		requireAggregateComparisonIssues(t, got)
	})

	t.Run("missing_earlier_process", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)
		a.Process = nil

		got := compareAggregateFixtures(a, b)

		if got.Process != nil || len(got.Activity) != 2 {
			t.Fatal("missing process affected independent activity")
		}

		requireAggregateComparisonIssues(
			t, got, "process_comparison_unavailable",
		)
	})

	t.Run("missing_later_process", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)
		b.Process = nil

		got := compareAggregateFixtures(a, b)

		if got.Process != nil || len(got.Activity) != 2 {
			t.Fatal("missing process affected independent activity")
		}

		requireAggregateComparisonIssues(
			t, got, "process_comparison_unavailable",
		)
	})

	t.Run("earlier_identity_mismatch", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)
		a.Process.PID++

		got := compareAggregateFixtures(a, b)

		if got.Process != nil || len(got.Activity) != 2 {
			t.Fatal("mismatched process identity accepted")
		}

		requireAggregateComparisonIssues(
			t, got, "process_identity_mismatch",
		)
	})

	t.Run("later_identity_mismatch", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)
		b.Process.PID++

		got := compareAggregateFixtures(a, b)

		if got.Process != nil || len(got.Activity) != 2 {
			t.Fatal("mismatched process identity accepted")
		}

		requireAggregateComparisonIssues(
			t, got, "process_identity_mismatch",
		)
	})

	t.Run("invalid_source_order", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)
		b.Process.ObservedAt = a.Process.ObservedAt

		got := compareAggregateFixtures(a, b)

		if got.Process == nil ||
			got.Process.State != ProcessNotComparable ||
			len(got.Process.Issues) == 0 ||
			len(got.Activity) != 2 {
			t.Fatal("invalid source order not isolated")
		}

		requireAggregateComparisonIssues(t, got)
	})
}

func TestObservationComparisonActivity(t *testing.T) {
	t.Run("unchanged_metadata", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)
		got := compareAggregateFixtures(a, b)

		if len(got.Activity) != 2 {
			t.Fatal("incorrect activity inventory")
		}

		for _, item := range got.Activity {
			if item.State != ActivityStillPresent ||
				item.MetadataChanged == nil ||
				*item.MetadataChanged {
				t.Fatal("unchanged metadata not preserved")
			}
		}

		requireAggregateComparisonIssues(t, got)
	})

	t.Run("changed_metadata", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		b.Activity[0].SizeBytes = comparisonPtr(int64(8192))

		got := compareAggregateFixtures(a, b)

		if len(got.Activity) != 2 ||
			got.Activity[0].SizeDeltaBytes == nil ||
			*got.Activity[0].SizeDeltaBytes != 4096 ||
			got.Activity[0].MetadataChanged == nil ||
			!*got.Activity[0].MetadataChanged ||
			got.Activity[1].MetadataChanged == nil ||
			*got.Activity[1].MetadataChanged {
			t.Fatal("independent metadata changes not preserved")
		}

		requireAggregateComparisonIssues(t, got)
	})

	t.Run("reordered_inventory", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		b.Activity[0], b.Activity[1] =
			b.Activity[1], b.Activity[0]

		got := compareAggregateFixtures(a, b)

		if len(got.Activity) != 2 ||
			got.Activity[0].Path != a.Activity[0].Path ||
			got.Activity[1].Path != a.Activity[1].Path {
			t.Fatal("path matching or result ordering changed")
		}

		requireAggregateComparisonIssues(t, got)
	})

	t.Run("unmatched_inventories", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		b.Activity[1].Path = "new.log"

		got := compareAggregateFixtures(a, b)

		if len(got.Activity) != 1 ||
			!reflect.DeepEqual(
				got.EarlierOnlyPaths,
				[]string{"evidence.json"},
			) ||
			!reflect.DeepEqual(
				got.LaterOnlyPaths,
				[]string{"new.log"},
			) {
			t.Fatal("unmatched paths not preserved")
		}

		requireAggregateComparisonIssues(
			t, got, "activity_inventory_mismatch",
		)
	})

	t.Run("case_sensitive_paths", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)
		b.Activity[0].Path = "Reviewer.log"

		got := compareAggregateFixtures(a, b)

		if len(got.Activity) != 1 ||
			len(got.EarlierOnlyPaths) != 1 ||
			len(got.LaterOnlyPaths) != 1 {
			t.Fatal("distinct path strings incorrectly merged")
		}

		requireAggregateComparisonIssues(
			t, got, "activity_inventory_mismatch",
		)
	})

	t.Run("duplicate_earlier_path", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)
		a.Activity = append(a.Activity, a.Activity[0])

		got := compareAggregateFixtures(a, b)

		if len(got.Activity) != 1 ||
			got.Activity[0].Path != "evidence.json" ||
			len(got.EarlierOnlyPaths) != 0 ||
			len(got.LaterOnlyPaths) != 0 {
			t.Fatal("duplicate path was not isolated")
		}

		requireAggregateComparisonIssues(
			t, got, "invalid_activity_inventory",
		)
	})

	t.Run("duplicate_later_path", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)
		b.Activity = append(b.Activity, b.Activity[0])

		got := compareAggregateFixtures(a, b)

		if len(got.Activity) != 1 ||
			got.Activity[0].Path != "evidence.json" {
			t.Fatal("duplicate path was not isolated")
		}

		requireAggregateComparisonIssues(
			t, got, "invalid_activity_inventory",
		)
	})

	t.Run("duplicate_both_inventories", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		a.Activity = append(a.Activity, a.Activity[0])
		b.Activity = append(b.Activity, b.Activity[0])

		got := compareAggregateFixtures(a, b)

		if len(got.Activity) != 1 {
			t.Fatal("ambiguous path compared")
		}

		requireAggregateComparisonIssues(
			t, got, "invalid_activity_inventory",
		)
	})

	t.Run("invalid_paths", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		a.Activity = append(a.Activity,
			ActivityObservation{Path: ""},
			ActivityObservation{Path: " \t"},
		)

		b.Activity = append(b.Activity,
			ActivityObservation{Path: "bad\x00path"},
		)

		got := compareAggregateFixtures(a, b)

		if len(got.Activity) != 2 ||
			len(got.EarlierOnlyPaths) != 0 ||
			len(got.LaterOnlyPaths) != 0 {
			t.Fatal("invalid paths entered comparison inventory")
		}

		requireAggregateComparisonIssues(
			t, got,
			"invalid_activity_inventory",
			"invalid_activity_inventory",
			"invalid_activity_inventory",
		)
	})

	t.Run("empty_inventories", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		a.Activity = nil
		b.Activity = nil

		got := compareAggregateFixtures(a, b)

		if got.Activity == nil ||
			len(got.Activity) != 0 ||
			got.Process == nil {
			t.Fatal("empty inventory contract violated")
		}

		requireAggregateComparisonIssues(t, got)
	})

	t.Run("unknown_activity_existence", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		b.Activity[0].Provenance = ProvenanceUnavailable
		b.Activity[0].Exists = nil
		b.Activity[0].SizeBytes = nil
		b.Activity[0].ModifiedAt = nil

		got := compareAggregateFixtures(a, b)

		if len(got.Activity) != 2 ||
			got.Activity[0].State != ActivityIndeterminate ||
			got.Activity[0].MetadataChanged != nil ||
			len(got.Activity[0].Issues) == 0 ||
			got.Activity[1].State != ActivityStillPresent {
			t.Fatal("unknown activity affected independent path")
		}

		requireAggregateComparisonIssues(t, got)
	})

	t.Run("invalid_source_order", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		b.Activity[0].ObservedAt = comparisonTime(
			a.Activity[0].ObservedAt,
		)

		got := compareAggregateFixtures(a, b)

		if len(got.Activity) != 2 ||
			got.Activity[0].State != ActivityNotComparable ||
			len(got.Activity[0].Issues) == 0 ||
			got.Activity[1].State != ActivityStillPresent {
			t.Fatal("invalid source order not isolated")
		}

		requireAggregateComparisonIssues(t, got)
	})
}

func TestObservationComparisonContract(t *testing.T) {
	t.Run("deterministic_result", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		first := compareAggregateFixtures(a, b)
		second := compareAggregateFixtures(a, b)

		if !reflect.DeepEqual(first, second) {
			t.Fatal("identical observations produced different results")
		}
	})

	t.Run("input_preservation", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		beforeA, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}

		beforeB, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}

		compareAggregateFixtures(a, b)

		afterA, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}

		afterB, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}

		if string(beforeA) != string(afterA) ||
			string(beforeB) != string(afterB) {
			t.Fatal("input observations modified")
		}
	})

	t.Run("UTC_normalization", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		zone := time.FixedZone("CST", -6*60*60)

		a.ObservedAt = a.ObservedAt.In(zone)
		b.ObservedAt = b.ObservedAt.In(zone)

		got := compareAggregateFixtures(a, b)

		if got.EarlierObservedAt == nil ||
			got.LaterObservedAt == nil ||
			got.EarlierObservedAt.Location() != time.UTC ||
			got.LaterObservedAt.Location() != time.UTC ||
			!got.EarlierObservedAt.Equal(a.ObservedAt) ||
			!got.LaterObservedAt.Equal(b.ObservedAt) {
			t.Fatal("aggregate timestamps changed")
		}
	})

	t.Run("JSON_withheld_contract", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		got := CompareObservations(a, b, ComparisonContext{})

		encoded, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}

		var fields map[string]any

		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}

		value, exists := fields["process"]

		if !exists || value != nil {
			t.Fatal("withheld process must be explicitly null")
		}

		for _, key := range []string{
			"activity",
			"earlier_only_paths",
			"later_only_paths",
		} {
			items, ok := fields[key].([]any)

			if !ok || len(items) != 0 {
				t.Fatalf("%s must be an empty array", key)
			}
		}

		if fields["common_context_asserted"] != false ||
			fields["provenance"] != "unavailable" {
			t.Fatal("withheld comparison provenance changed")
		}
	})

	t.Run("independent_issue_order", func(t *testing.T) {
		a, b := aggregateComparisonFixtures(t)

		a.Process = nil
		a.Activity = append(a.Activity, a.Activity[0])
		b.Activity[1].Path = "other.json"

		got := compareAggregateFixtures(a, b)

		requireAggregateComparisonIssues(
			t, got,
			"process_comparison_unavailable",
			"invalid_activity_inventory",
			"activity_inventory_mismatch",
		)

		if len(got.EarlierOnlyPaths) != 1 ||
			len(got.LaterOnlyPaths) != 1 {
			t.Fatal("independent inventory differences lost")
		}
	})
}
