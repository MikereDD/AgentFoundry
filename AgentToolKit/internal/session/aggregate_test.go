package session

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/platform"
)

type aggregateProcessFunc func(int) (platform.ProcessInfo, error)

func (f aggregateProcessFunc) CollectProcess(
	pid int,
) (platform.ProcessInfo, error) {
	return f(pid)
}

type aggregateActivityFunc func(string) (ActivityObservation, error)

func (f aggregateActivityFunc) CollectActivity(
	path string,
) (ActivityObservation, error) {
	return f(path)
}

type aggregateFixture struct {
	collector   ObservationCollector
	request     ObservationRequest
	calls       []string
	system      platform.SystemInfo
	process     platform.ProcessInfo
	activity    ActivityObservation
	systemErr   error
	processErr  error
	activityErr error
	now         time.Time
}

func newAggregateFixture() *aggregateFixture {
	stamp := time.Date(
		2026, 12, 29, 18, 0, 0, 0, time.UTC,
	)

	f := &aggregateFixture{
		now:   stamp,
		calls: []string{},
		request: ObservationRequest{
			PID:           1234,
			ActivityPaths: []string{"reviewer.log", "evidence.json"},
		},
		system: platform.SystemInfo{
			ObservedAt:           stamp.Add(time.Second),
			Hostname:             "test-host",
			OS:                   "windows",
			Architecture:         "amd64",
			LogicalCPUsAvailable: 8,
			GoVersion:            "go1.27.0",
			PID:                  5678,
		},
		process: platform.ProcessInfo{
			ObservedAt: stamp.Add(2 * time.Second),
			PID:        1234,
			Exists:     comparisonPtr(true),
			ParentPID:  comparisonPtr(100),
			Name:       comparisonPtr("reviewer"),
			StartedAt:  comparisonPtr(stamp.Add(-time.Hour)),
			ElapsedMS:  comparisonPtr(int64(3602000)),
		},
		activity: ActivityObservation{
			ObservedAt: comparisonPtr(stamp.Add(3 * time.Second)),
			Provenance: ProvenanceObserved,
			Exists:     comparisonPtr(true),
			SizeBytes:  comparisonPtr(int64(4096)),
			ModifiedAt: comparisonPtr(stamp),
		},
	}

	f.collector = ObservationCollector{
		Now: func() time.Time {
			f.calls = append(f.calls, "now")
			return f.now
		},
		System: func() (platform.SystemInfo, error) {
			f.calls = append(f.calls, "system")
			return f.system, f.systemErr
		},
		Process: aggregateProcessFunc(
			func(pid int) (platform.ProcessInfo, error) {
				f.calls = append(f.calls, "process")
				return f.process, f.processErr
			},
		),
		Activity: aggregateActivityFunc(
			func(path string) (ActivityObservation, error) {
				f.calls = append(f.calls, "activity:"+path)
				info := f.activity
				info.Path = path
				return info, f.activityErr
			},
		),
	}

	return f
}

func requireAggregateResult(
	t *testing.T,
	f *aggregateFixture,
) Observation {
	t.Helper()

	got, err := f.collector.Collect(f.request)

	if err != nil {
		t.Fatalf("unexpected aggregation error: %v", err)
	}

	if got.RequestedPID != f.request.PID ||
		got.Activity == nil || got.Issues == nil {
		t.Fatalf("invalid aggregate contract: %+v", got)
	}

	return got
}

func requireAggregateIssues(
	t *testing.T,
	got Observation,
	expected ...string,
) {
	t.Helper()

	if len(got.Issues) != len(expected) {
		t.Fatalf("unexpected issues: %+v", got.Issues)
	}

	for i, code := range expected {
		issue := got.Issues[i]

		if issue.Code != code ||
			issue.Source == "" ||
			issue.Message == "" {
			t.Fatalf("unexpected issue %d: %+v", i, issue)
		}
	}
}

func TestAggregateValidation(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*aggregateFixture)
	}{
		{"zero_pid", func(f *aggregateFixture) {
			f.request.PID = 0
		}},
		{"negative_pid", func(f *aggregateFixture) {
			f.request.PID = -1
		}},
		{"pid_above_limit", func(f *aggregateFixture) {
			f.request.PID = 2147483648
		}},
		{"empty_path", func(f *aggregateFixture) {
			f.request.ActivityPaths = []string{""}
		}},
		{"whitespace_path", func(f *aggregateFixture) {
			f.request.ActivityPaths = []string{" \t"}
		}},
		{"embedded_nul", func(f *aggregateFixture) {
			f.request.ActivityPaths = []string{"log\x00"}
		}},
		{"duplicate_path", func(f *aggregateFixture) {
			f.request.ActivityPaths = []string{"log", "log"}
		}},
		{"invalid_later_path", func(f *aggregateFixture) {
			f.request.ActivityPaths = []string{"valid.log", ""}
		}},
		{"missing_system_collector", func(f *aggregateFixture) {
			f.collector.System = nil
		}},
		{"missing_process_collector", func(f *aggregateFixture) {
			f.collector.Process = nil
		}},
		{"missing_activity_collector", func(f *aggregateFixture) {
			f.collector.Activity = nil
		}},
		{"missing_clock", func(f *aggregateFixture) {
			f.collector.Now = nil
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newAggregateFixture()
			tc.modify(f)

			_, err := f.collector.Collect(f.request)

			if err == nil {
				t.Fatal("invalid request or configuration accepted")
			}

			if len(f.calls) != 0 {
				t.Fatalf("unexpected collector calls: %v", f.calls)
			}
		})
	}

	t.Run("zero_initialization_time", func(t *testing.T) {
		f := newAggregateFixture()
		f.now = time.Time{}

		_, err := f.collector.Collect(f.request)

		if err == nil ||
			!reflect.DeepEqual(f.calls, []string{"now"}) {
			t.Fatalf("unexpected result: %v %v", err, f.calls)
		}
	})
}

func TestAggregateSuccess(t *testing.T) {
	t.Run("complete_observation", func(t *testing.T) {
		f := newAggregateFixture()
		got := requireAggregateResult(t, f)

		if got.System == nil || got.Process == nil ||
			len(got.Activity) != 2 {
			t.Fatalf("missing observations: %+v", got)
		}

		if !reflect.DeepEqual(*got.System, f.system) ||
			!reflect.DeepEqual(*got.Process, f.process) {
			t.Fatal("collector metadata changed")
		}

		for i, info := range got.Activity {
			expected := f.activity
			expected.Path = f.request.ActivityPaths[i]

			if !reflect.DeepEqual(info, expected) {
				t.Fatalf("activity metadata changed: %+v", info)
			}
		}

		requireAggregateIssues(t, got)
	})

	t.Run("collection_order", func(t *testing.T) {
		f := newAggregateFixture()
		requireAggregateResult(t, f)

		expected := []string{
			"now", "system", "process",
			"activity:reviewer.log",
			"activity:evidence.json",
		}

		if !reflect.DeepEqual(f.calls, expected) {
			t.Fatalf("unexpected collection order: %v", f.calls)
		}
	})

	t.Run("no_activity_requested", func(t *testing.T) {
		f := newAggregateFixture()
		f.request.ActivityPaths = nil
		f.collector.Activity = nil

		got := requireAggregateResult(t, f)

		if len(got.Activity) != 0 ||
			!reflect.DeepEqual(
				f.calls, []string{"now", "system", "process"},
			) {
			t.Fatal("unexpected activity collection")
		}

		requireAggregateIssues(t, got)
	})

	t.Run("confirmed_process_absence", func(t *testing.T) {
		f := newAggregateFixture()
		f.process.Exists = comparisonPtr(false)
		clearProcessComparisonMetadata(&f.process)

		got := requireAggregateResult(t, f)

		if got.Process == nil || got.Process.Exists == nil ||
			*got.Process.Exists {
			t.Fatal("confirmed absence not preserved")
		}

		requireAggregateIssues(t, got)
	})

	t.Run("confirmed_activity_absence", func(t *testing.T) {
		f := newAggregateFixture()
		f.activity.Exists = comparisonPtr(false)
		f.activity.SizeBytes = nil
		f.activity.ModifiedAt = nil

		got := requireAggregateResult(t, f)

		for _, info := range got.Activity {
			if info.Exists == nil || *info.Exists ||
				info.SizeBytes != nil || info.ModifiedAt != nil {
				t.Fatal("activity absence not preserved")
			}
		}

		requireAggregateIssues(t, got)
	})

	t.Run("exact_path_preservation", func(t *testing.T) {
		f := newAggregateFixture()
		f.request.ActivityPaths = []string{
			"Log.txt", "log.txt", "  log with spaces  ",
		}

		got := requireAggregateResult(t, f)

		if len(got.Activity) != len(f.request.ActivityPaths) {
			t.Fatal("activity inventory changed")
		}

		for i, path := range f.request.ActivityPaths {
			if got.Activity[i].Path != path {
				t.Fatal("requested path changed")
			}
		}

		requireAggregateIssues(t, got)
	})
}

func TestAggregateSystemFailures(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*aggregateFixture)
		code   string
	}{
		{
			"collection_error",
			func(f *aggregateFixture) {
				f.systemErr = errors.New("system unavailable")
			},
			"system_collection_failed",
		},
		{
			"missing_timestamp",
			func(f *aggregateFixture) {
				f.system.ObservedAt = time.Time{}
			},
			"invalid_system_observation",
		},
		{
			"missing_hostname",
			func(f *aggregateFixture) {
				f.system.Hostname = ""
			},
			"invalid_system_observation",
		},
		{
			"missing_os",
			func(f *aggregateFixture) {
				f.system.OS = ""
			},
			"invalid_system_observation",
		},
		{
			"missing_architecture",
			func(f *aggregateFixture) {
				f.system.Architecture = ""
			},
			"invalid_system_observation",
		},
		{
			"missing_go_version",
			func(f *aggregateFixture) {
				f.system.GoVersion = ""
			},
			"invalid_system_observation",
		},
		{
			"invalid_cpu_count",
			func(f *aggregateFixture) {
				f.system.LogicalCPUsAvailable = 0
			},
			"invalid_system_observation",
		},
		{
			"invalid_collector_pid",
			func(f *aggregateFixture) {
				f.system.PID = 0
			},
			"invalid_system_observation",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newAggregateFixture()
			tc.modify(f)

			got := requireAggregateResult(t, f)

			if got.System != nil || got.Process == nil ||
				len(got.Activity) != 2 {
				t.Fatal("system failure was not isolated")
			}

			requireAggregateIssues(t, got, tc.code)
		})
	}
}

func TestAggregateProcessFailures(t *testing.T) {
	tests := []struct {
		name     string
		modify   func(*aggregateFixture)
		retained bool
		issues   []string
	}{
		{
			"valid_partial_with_error",
			func(f *aggregateFixture) {
				f.processErr = errors.New("timing unavailable")
				f.process.StartedAt = nil
				f.process.ElapsedMS = nil
			},
			true,
			[]string{
				"process_collection_failed",
				"process_metadata_incomplete",
			},
		},
		{
			"unknown_existence",
			func(f *aggregateFixture) {
				f.process.Exists = nil
				clearProcessComparisonMetadata(&f.process)
			},
			true,
			[]string{"process_existence_unavailable"},
		},
		{
			"incorrect_pid",
			func(f *aggregateFixture) {
				f.process.PID++
			},
			false,
			[]string{"process_identity_mismatch"},
		},
		{
			"missing_timestamp",
			func(f *aggregateFixture) {
				f.process.ObservedAt = time.Time{}
			},
			false,
			[]string{"process_timestamp_unavailable"},
		},
		{
			"inconsistent_metadata",
			func(f *aggregateFixture) {
				f.process.Exists = comparisonPtr(false)
			},
			false,
			[]string{"invalid_process_observation"},
		},
		{
			"incomplete_without_error",
			func(f *aggregateFixture) {
				f.process.Name = nil
			},
			true,
			[]string{"process_metadata_incomplete"},
		},
		{
			"complete_with_cleanup_error",
			func(f *aggregateFixture) {
				f.processErr = errors.New("cleanup failed")
			},
			true,
			[]string{"process_collection_failed"},
		},
		{
			"absence_with_error",
			func(f *aggregateFixture) {
				f.process.Exists = comparisonPtr(false)
				clearProcessComparisonMetadata(&f.process)
				f.processErr = errors.New("cleanup failed")
			},
			true,
			[]string{"process_collection_failed"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newAggregateFixture()
			tc.modify(f)

			got := requireAggregateResult(t, f)

			if (got.Process != nil) != tc.retained ||
				got.System == nil || len(got.Activity) != 2 {
				t.Fatal("process failure was not isolated")
			}

			if tc.retained &&
				!reflect.DeepEqual(*got.Process, f.process) {
				t.Fatal("valid process metadata changed")
			}

			requireAggregateIssues(t, got, tc.issues...)
		})
	}
}

func TestAggregateActivityFailures(t *testing.T) {
	tests := []struct {
		name     string
		modify   func(*aggregateFixture)
		retained bool
		issues   []string
	}{
		{
			"query_failure",
			func(f *aggregateFixture) {
				f.activityErr = errors.New("access denied")
				f.activity.Provenance = ProvenanceUnavailable
				f.activity.Exists = nil
				f.activity.SizeBytes = nil
				f.activity.ModifiedAt = nil
			},
			true,
			[]string{
				"activity_collection_failed",
				"activity_existence_unavailable",
			},
		},
		{
			"partial_metadata",
			func(f *aggregateFixture) {
				f.activityErr = errors.New("not a regular file")
				f.activity.SizeBytes = nil
				f.activity.ModifiedAt = nil
			},
			true,
			[]string{
				"activity_collection_failed",
				"activity_metadata_incomplete",
			},
		},
		{
			"incorrect_path",
			func(f *aggregateFixture) {
				f.collector.Activity = aggregateActivityFunc(
					func(path string) (ActivityObservation, error) {
						info := f.activity
						info.Path = "unexpected.log"
						return info, nil
					},
				)
			},
			false,
			[]string{"activity_identity_mismatch"},
		},
		{
			"missing_timestamp",
			func(f *aggregateFixture) {
				f.activity.ObservedAt = nil
			},
			false,
			[]string{"activity_timestamp_unavailable"},
		},
		{
			"negative_size",
			func(f *aggregateFixture) {
				f.activity.SizeBytes = comparisonPtr(int64(-1))
			},
			false,
			[]string{"invalid_activity_observation"},
		},
		{
			"unavailable_with_metadata",
			func(f *aggregateFixture) {
				f.activity.Provenance = ProvenanceUnavailable
			},
			false,
			[]string{"invalid_activity_observation"},
		},
		{
			"observed_without_existence",
			func(f *aggregateFixture) {
				f.activity.Exists = nil
				f.activity.SizeBytes = nil
				f.activity.ModifiedAt = nil
			},
			false,
			[]string{"invalid_activity_observation"},
		},
		{
			"derived_provenance",
			func(f *aggregateFixture) {
				f.activity.Provenance = ProvenanceDerived
			},
			false,
			[]string{"invalid_activity_observation"},
		},
		{
			"incomplete_without_error",
			func(f *aggregateFixture) {
				f.activity.SizeBytes = nil
			},
			true,
			[]string{"activity_metadata_incomplete"},
		},
		{
			"absent_with_metadata",
			func(f *aggregateFixture) {
				f.activity.Exists = comparisonPtr(false)
			},
			false,
			[]string{"invalid_activity_observation"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newAggregateFixture()
			f.request.ActivityPaths = []string{"reviewer.log"}
			tc.modify(f)

			got := requireAggregateResult(t, f)

			if got.System == nil || got.Process == nil ||
				len(got.Activity) != 1 {
				t.Fatal("activity failure was not isolated")
			}

			info := got.Activity[0]

			if info.Path != "reviewer.log" {
				t.Fatal("requested activity identity lost")
			}

			if tc.retained {
				expected := f.activity
				expected.Path = "reviewer.log"

				if !reflect.DeepEqual(info, expected) {
					t.Fatal("valid activity metadata changed")
				}
			} else if info.Provenance != ProvenanceUnavailable ||
				info.ObservedAt != nil || info.Exists != nil ||
				info.SizeBytes != nil || info.ModifiedAt != nil {
				t.Fatal("invalid observation metadata retained")
			}

			requireAggregateIssues(t, got, tc.issues...)
		})
	}
}

func TestAggregateContract(t *testing.T) {
	t.Run("multiple_independent_failures", func(t *testing.T) {
		f := newAggregateFixture()
		f.systemErr = errors.New("system failure")
		f.processErr = errors.New("process failure")
		f.process.Exists = nil
		clearProcessComparisonMetadata(&f.process)

		f.collector.Activity = aggregateActivityFunc(
			func(path string) (ActivityObservation, error) {
				f.calls = append(f.calls, "activity:"+path)

				info := f.activity
				info.Path = path

				if path == "reviewer.log" {
					info.Provenance = ProvenanceUnavailable
					info.Exists = nil
					info.SizeBytes = nil
					info.ModifiedAt = nil
					return info, errors.New("access denied")
				}

				return info, nil
			},
		)

		got := requireAggregateResult(t, f)

		if got.System != nil || got.Process == nil ||
			len(got.Activity) != 2 ||
			got.Activity[0].Exists != nil ||
			got.Activity[1].Exists == nil ||
			!*got.Activity[1].Exists {
			t.Fatal("independent observations not preserved")
		}

		requireAggregateIssues(
			t, got,
			"system_collection_failed",
			"process_collection_failed",
			"process_existence_unavailable",
			"activity_collection_failed",
			"activity_existence_unavailable",
		)

		expected := []string{
			"system", "process", "process",
			"activity:reviewer.log", "activity:reviewer.log",
		}

		for i, source := range expected {
			if got.Issues[i].Source != source {
				t.Fatal("issue source or ordering changed")
			}
		}
	})

	t.Run("independent_timestamps", func(t *testing.T) {
		f := newAggregateFixture()
		zone := time.FixedZone("CST", -6*60*60)

		f.now = f.now.In(zone)
		f.system.ObservedAt = f.system.ObservedAt.In(zone)
		f.process.ObservedAt = f.process.ObservedAt.In(zone)
		f.activity.ObservedAt = comparisonPtr(
			f.activity.ObservedAt.In(zone),
		)

		got := requireAggregateResult(t, f)

		stamps := []time.Time{
			got.ObservedAt,
			got.System.ObservedAt,
			got.Process.ObservedAt,
			*got.Activity[0].ObservedAt,
		}

		expected := []time.Time{
			f.now, f.system.ObservedAt,
			f.process.ObservedAt, *f.activity.ObservedAt,
		}

		for i, stamp := range stamps {
			if stamp.Location() != time.UTC ||
				!stamp.Equal(expected[i]) {
				t.Fatal("timestamp changed")
			}
		}
	})

	t.Run("defensive_pointer_copies", func(t *testing.T) {
		f := newAggregateFixture()
		got := requireAggregateResult(t, f)

		*got.Process.Exists = false
		*got.Process.ParentPID = -1
		*got.Process.Name = "changed"
		*got.Process.StartedAt = time.Time{}
		*got.Process.ElapsedMS = -1

		*got.Activity[0].Exists = false
		*got.Activity[0].SizeBytes = -1
		*got.Activity[0].ObservedAt = time.Time{}
		*got.Activity[0].ModifiedAt = time.Time{}

		if !*f.process.Exists ||
			*f.process.ParentPID != 100 ||
			*f.process.Name != "reviewer" ||
			f.process.StartedAt.IsZero() ||
			*f.process.ElapsedMS != 3602000 ||
			!*f.activity.Exists ||
			*f.activity.SizeBytes != 4096 ||
			f.activity.ObservedAt.IsZero() ||
			f.activity.ModifiedAt.IsZero() {
			t.Fatal("aggregate shares mutable source pointers")
		}

		if !*got.Activity[1].Exists ||
			*got.Activity[1].SizeBytes != 4096 {
			t.Fatal("activity observations share mutable pointers")
		}
	})

	t.Run("deterministic_result", func(t *testing.T) {
		f := newAggregateFixture()

		a := requireAggregateResult(t, f)
		b := requireAggregateResult(t, f)

		if !reflect.DeepEqual(a, b) {
			t.Fatal("identical inputs produced different observations")
		}
	})

	t.Run("JSON_empty_and_unavailable", func(t *testing.T) {
		f := newAggregateFixture()
		f.systemErr = errors.New("system unavailable")
		f.process.PID++
		f.request.ActivityPaths = nil

		got := requireAggregateResult(t, f)

		encoded, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}

		var fields map[string]any

		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}

		for _, key := range []string{"system", "process"} {
			value, exists := fields[key]

			if !exists || value != nil {
				t.Fatalf("%s must be explicitly null", key)
			}
		}

		activity, ok := fields["activity"].([]any)

		if !ok || len(activity) != 0 {
			t.Fatal("activity must be an empty array")
		}

		issues, ok := fields["issues"].([]any)

		if !ok || len(issues) != 2 {
			t.Fatal("incorrect issue serialization")
		}
	})
}
