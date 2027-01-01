package session

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/platform"
)

func processComparisonFixtures() (
	platform.ProcessInfo, platform.ProcessInfo,
) {
	stamp := time.Date(
		2026, 12, 29, 18, 0, 0, 0, time.UTC,
	)

	started := stamp.Add(-time.Hour)

	a := platform.ProcessInfo{
		PID:        1234,
		ObservedAt: stamp,
		Exists:     comparisonPtr(true),
		ParentPID:  comparisonPtr(100),
		Name:       comparisonPtr("reviewer"),
		StartedAt:  comparisonPtr(started),
		ElapsedMS:  comparisonPtr(int64(3600000)),
	}

	b := platform.ProcessInfo{
		PID:        a.PID,
		ObservedAt: stamp.Add(time.Minute),
		Exists:     comparisonPtr(true),
		ParentPID:  comparisonPtr(100),
		Name:       comparisonPtr("reviewer"),
		StartedAt:  comparisonPtr(started),
		ElapsedMS:  comparisonPtr(int64(3660000)),
	}

	return a, b
}

func clearProcessComparisonMetadata(
	value *platform.ProcessInfo,
) {
	value.ParentPID = nil
	value.Name = nil
	value.StartedAt = nil
	value.ElapsedMS = nil
}

func TestProcessComparisonIdentity(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*platform.ProcessInfo, *platform.ProcessInfo)
		state   ProcessComparisonState
		matched *bool
		issue   string
	}{
		{
			"matching_identity",
			func(a, b *platform.ProcessInfo) {},
			ProcessIdentityMatched,
			comparisonPtr(true),
			"",
		},
		{
			"changed_creation_time",
			func(a, b *platform.ProcessInfo) {
				b.StartedAt = comparisonPtr(
					b.StartedAt.Add(time.Second),
				)
			},
			ProcessIdentityChanged,
			comparisonPtr(false),
			"",
		},
		{
			"different_pid",
			func(a, b *platform.ProcessInfo) {
				b.PID++
			},
			ProcessDifferentPID,
			comparisonPtr(false),
			"",
		},
		{
			"earlier_creation_unavailable",
			func(a, b *platform.ProcessInfo) {
				a.StartedAt = nil
			},
			ProcessIdentityUnverified,
			nil,
			"process_identity_unavailable",
		},
		{
			"later_creation_unavailable",
			func(a, b *platform.ProcessInfo) {
				b.StartedAt = nil
			},
			ProcessIdentityUnverified,
			nil,
			"process_identity_unavailable",
		},
		{
			"both_creation_times_unavailable",
			func(a, b *platform.ProcessInfo) {
				a.StartedAt = nil
				b.StartedAt = nil
			},
			ProcessIdentityUnverified,
			nil,
			"process_identity_unavailable",
		},
		{
			"zero_creation_timestamp",
			func(a, b *platform.ProcessInfo) {
				b.StartedAt = comparisonPtr(time.Time{})
			},
			ProcessIdentityUnverified,
			nil,
			"process_identity_unavailable",
		},
		{
			"equivalent_creation_different_zone",
			func(a, b *platform.ProcessInfo) {
				b.StartedAt = comparisonPtr(
					b.StartedAt.In(
						time.FixedZone("CST", -6*60*60),
					),
				)
			},
			ProcessIdentityMatched,
			comparisonPtr(true),
			"",
		},
		{
			"name_changed",
			func(a, b *platform.ProcessInfo) {
				b.Name = comparisonPtr("renamed")
			},
			ProcessIdentityMatched,
			comparisonPtr(true),
			"",
		},
		{
			"parent_changed",
			func(a, b *platform.ProcessInfo) {
				b.ParentPID = comparisonPtr(200)
			},
			ProcessIdentityMatched,
			comparisonPtr(true),
			"",
		},
		{
			"elapsed_decreased",
			func(a, b *platform.ProcessInfo) {
				b.ElapsedMS = comparisonPtr(int64(1))
			},
			ProcessIdentityMatched,
			comparisonPtr(true),
			"",
		},
		{
			"elapsed_unavailable",
			func(a, b *platform.ProcessInfo) {
				b.ElapsedMS = nil
			},
			ProcessIdentityMatched,
			comparisonPtr(true),
			"",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, b := processComparisonFixtures()
			tc.modify(&a, &b)

			got := CompareProcess(a, b)

			if got.State != tc.state ||
				got.Provenance != ProvenanceDerived {
				t.Fatalf("unexpected result: %+v", got)
			}

			requireComparisonValue(
				t, "identity matched",
				got.IdentityMatched, tc.matched,
			)

			requireProcessComparisonIssue(t, got, tc.issue)
		})
	}
}

func requireProcessComparisonIssue(
	t *testing.T,
	got ProcessComparison,
	code string,
) {
	t.Helper()

	if got.Issues == nil {
		t.Fatal("issues must not be nil")
	}

	if code == "" {
		if len(got.Issues) != 0 {
			t.Fatalf("unexpected issues: %+v", got.Issues)
		}
		return
	}

	if len(got.Issues) != 1 ||
		got.Issues[0].Source != "process_comparison" ||
		got.Issues[0].Code != code ||
		got.Issues[0].Message == "" {
		t.Fatalf("incorrect issues: %+v", got.Issues)
	}
}

func TestProcessComparisonPresence(t *testing.T) {
	tests := []struct {
		name         string
		before       bool
		after        bool
		differentPID bool
		state        ProcessComparisonState
	}{
		{
			"appeared", false, true, false,
			ProcessAppeared,
		},
		{
			"disappeared", true, false, false,
			ProcessDisappeared,
		},
		{
			"still_absent", false, false, false,
			ProcessStillAbsent,
		},
		{
			"different_pid_earlier_absent",
			false, true, true, ProcessDifferentPID,
		},
		{
			"different_pid_later_absent",
			true, false, true, ProcessDifferentPID,
		},
		{
			"different_pid_both_absent",
			false, false, true, ProcessDifferentPID,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, b := processComparisonFixtures()

			a.Exists = comparisonPtr(tc.before)
			b.Exists = comparisonPtr(tc.after)

			if !tc.before {
				clearProcessComparisonMetadata(&a)
			}

			if !tc.after {
				clearProcessComparisonMetadata(&b)
			}

			if tc.differentPID {
				b.PID++
			}

			got := CompareProcess(a, b)

			if got.State != tc.state ||
				got.Provenance != ProvenanceDerived ||
				got.IdentityMatched != nil {
				t.Fatalf("unexpected result: %+v", got)
			}

			requireComparisonValue(
				t, "earlier exists", got.EarlierExists, a.Exists,
			)

			requireComparisonValue(
				t, "later exists", got.LaterExists, b.Exists,
			)

			requireProcessComparisonIssue(t, got, "")
		})
	}
}

func TestProcessComparisonRejected(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*platform.ProcessInfo, *platform.ProcessInfo)
		state  ProcessComparisonState
		issue  string
	}{
		{
			"zero_pid",
			func(a, b *platform.ProcessInfo) { a.PID = 0 },
			ProcessNotComparable, "invalid_process_id",
		},
		{
			"negative_pid",
			func(a, b *platform.ProcessInfo) { b.PID = -1 },
			ProcessNotComparable, "invalid_process_id",
		},
		{
			"pid_above_limit",
			func(a, b *platform.ProcessInfo) {
				b.PID = 2147483648
			},
			ProcessNotComparable, "invalid_process_id",
		},
		{
			"earlier_timestamp_missing",
			func(a, b *platform.ProcessInfo) {
				a.ObservedAt = time.Time{}
			},
			ProcessNotComparable, "observation_time_unavailable",
		},
		{
			"later_timestamp_missing",
			func(a, b *platform.ProcessInfo) {
				b.ObservedAt = time.Time{}
			},
			ProcessNotComparable, "observation_time_unavailable",
		},
		{
			"equal_observation_times",
			func(a, b *platform.ProcessInfo) {
				b.ObservedAt = a.ObservedAt
			},
			ProcessNotComparable, "invalid_observation_order",
		},
		{
			"reversed_observation_times",
			func(a, b *platform.ProcessInfo) {
				b.ObservedAt = a.ObservedAt.Add(-time.Second)
			},
			ProcessNotComparable, "invalid_observation_order",
		},
		{
			"earlier_existence_unknown",
			func(a, b *platform.ProcessInfo) {
				a.Exists = nil
				clearProcessComparisonMetadata(a)
			},
			ProcessIndeterminate, "existence_unavailable",
		},
		{
			"later_existence_unknown",
			func(a, b *platform.ProcessInfo) {
				b.Exists = nil
				clearProcessComparisonMetadata(b)
			},
			ProcessIndeterminate, "existence_unavailable",
		},
		{
			"different_pid_unknown_existence",
			func(a, b *platform.ProcessInfo) {
				b.PID++
				b.Exists = nil
				clearProcessComparisonMetadata(b)
			},
			ProcessIndeterminate, "existence_unavailable",
		},
		{
			"unknown_existence_with_metadata",
			func(a, b *platform.ProcessInfo) {
				a.Exists = nil
			},
			ProcessIndeterminate, "invalid_process_metadata",
		},
		{
			"absent_with_parent",
			func(a, b *platform.ProcessInfo) {
				a.Exists = comparisonPtr(false)
				clearProcessComparisonMetadata(a)
				a.ParentPID = comparisonPtr(100)
			},
			ProcessIndeterminate, "invalid_process_metadata",
		},
		{
			"absent_with_name",
			func(a, b *platform.ProcessInfo) {
				a.Exists = comparisonPtr(false)
				clearProcessComparisonMetadata(a)
				a.Name = comparisonPtr("reviewer")
			},
			ProcessIndeterminate, "invalid_process_metadata",
		},
		{
			"absent_with_creation_time",
			func(a, b *platform.ProcessInfo) {
				b.Exists = comparisonPtr(false)
				clearProcessComparisonMetadata(b)
				b.StartedAt = comparisonPtr(b.ObservedAt)
			},
			ProcessIndeterminate, "invalid_process_metadata",
		},
		{
			"absent_with_elapsed",
			func(a, b *platform.ProcessInfo) {
				b.Exists = comparisonPtr(false)
				clearProcessComparisonMetadata(b)
				b.ElapsedMS = comparisonPtr(int64(0))
			},
			ProcessIndeterminate, "invalid_process_metadata",
		},
		{
			"negative_parent",
			func(a, b *platform.ProcessInfo) {
				b.ParentPID = comparisonPtr(-1)
			},
			ProcessIndeterminate, "invalid_process_metadata",
		},
		{
			"negative_elapsed",
			func(a, b *platform.ProcessInfo) {
				a.ElapsedMS = comparisonPtr(int64(-1))
			},
			ProcessIndeterminate, "invalid_process_metadata",
		},
		{
			"creation_after_observation",
			func(a, b *platform.ProcessInfo) {
				b.StartedAt = comparisonPtr(
					b.ObservedAt.Add(time.Second),
				)
			},
			ProcessIndeterminate, "invalid_process_metadata",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, b := processComparisonFixtures()
			tc.modify(&a, &b)

			got := CompareProcess(a, b)

			if got.State != tc.state ||
				got.Provenance != ProvenanceUnavailable ||
				got.IdentityMatched != nil {
				t.Fatalf("unexpected result: %+v", got)
			}

			requireProcessComparisonIssue(t, got, tc.issue)
		})
	}
}

func TestProcessComparisonContract(t *testing.T) {
	t.Run("input_preservation", func(t *testing.T) {
		a, b := processComparisonFixtures()

		before, err := json.Marshal([]platform.ProcessInfo{a, b})
		if err != nil {
			t.Fatal(err)
		}

		CompareProcess(a, b)

		after, err := json.Marshal([]platform.ProcessInfo{a, b})
		if err != nil {
			t.Fatal(err)
		}

		if string(before) != string(after) {
			t.Fatal("comparison modified its inputs")
		}
	})

	t.Run("deterministic_result", func(t *testing.T) {
		a, b := processComparisonFixtures()

		if !reflect.DeepEqual(
			CompareProcess(a, b),
			CompareProcess(a, b),
		) {
			t.Fatal("comparison is not deterministic")
		}
	})

	t.Run("result_pointer_independence", func(t *testing.T) {
		a, b := processComparisonFixtures()
		got := CompareProcess(a, b)

		*got.EarlierExists = false
		*got.LaterExists = false
		*got.EarlierStartedAt = time.Time{}
		*got.LaterStartedAt = time.Time{}
		*got.EarlierObservedAt = time.Time{}
		*got.LaterObservedAt = time.Time{}

		if !*a.Exists || !*b.Exists ||
			a.StartedAt.IsZero() || b.StartedAt.IsZero() ||
			a.ObservedAt.IsZero() || b.ObservedAt.IsZero() {
			t.Fatal("result shares mutable input pointers")
		}
	})

	t.Run("timestamp_normalization", func(t *testing.T) {
		a, b := processComparisonFixtures()
		zone := time.FixedZone("CST", -6*60*60)

		a.ObservedAt = a.ObservedAt.In(zone)
		b.ObservedAt = b.ObservedAt.In(zone)
		a.StartedAt = comparisonPtr(a.StartedAt.In(zone))
		b.StartedAt = comparisonPtr(b.StartedAt.In(zone))

		got := CompareProcess(a, b)

		for _, stamp := range []*time.Time{
			got.EarlierObservedAt,
			got.LaterObservedAt,
			got.EarlierStartedAt,
			got.LaterStartedAt,
		} {
			if stamp == nil || stamp.Location() != time.UTC {
				t.Fatal("timestamp not normalized to UTC")
			}
		}

		if !got.EarlierObservedAt.Equal(a.ObservedAt) ||
			!got.LaterObservedAt.Equal(b.ObservedAt) ||
			!got.EarlierStartedAt.Equal(*a.StartedAt) ||
			!got.LaterStartedAt.Equal(*b.StartedAt) {
			t.Fatal("timestamp instant changed")
		}
	})

	t.Run("JSON_identity_semantics", func(t *testing.T) {
		for _, expected := range []any{true, false, nil} {
			a, b := processComparisonFixtures()

			switch expected {
			case false:
				b.PID++
			case nil:
				b.StartedAt = nil
			}

			encoded, err := json.Marshal(CompareProcess(a, b))
			if err != nil {
				t.Fatal(err)
			}

			var fields map[string]any

			if err := json.Unmarshal(encoded, &fields); err != nil {
				t.Fatal(err)
			}

			value, exists := fields["identity_matched"]

			if !exists || value != expected {
				t.Fatalf("incorrect JSON identity: %v", value)
			}

			if _, ok := fields["issues"].([]any); !ok {
				t.Fatal("issues must be a JSON array")
			}
		}
	})

	t.Run("JSON_absence_semantics", func(t *testing.T) {
		a, b := processComparisonFixtures()

		b.Exists = comparisonPtr(false)
		clearProcessComparisonMetadata(&b)

		encoded, err := json.Marshal(CompareProcess(a, b))
		if err != nil {
			t.Fatal(err)
		}

		var fields map[string]any

		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}

		if fields["earlier_exists"] != true ||
			fields["later_exists"] != false ||
			fields["state"] != "disappeared" {
			t.Fatal("incorrect presence semantics")
		}

		for _, name := range []string{
			"later_started_at",
			"identity_matched",
		} {
			value, exists := fields[name]

			if !exists || value != nil {
				t.Fatalf("%s must be explicitly null", name)
			}
		}
	})
}
