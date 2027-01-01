package main

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/platform"
	"agentfoundry.local/agenttoolkit/internal/session"
)

func healthTestPtr[T any](value T) *T {
	return &value
}

func healthTestOptions(interval time.Duration) sessionHealthOptions {
	return sessionHealthOptions{
		request: session.ObservationRequest{
			PID:           1234,
			ActivityPaths: []string{"reviewer.log"},
		},
		interval: interval,
	}
}

func healthTestObservation(
	request session.ObservationRequest,
	stamp time.Time,
) session.Observation {
	result := session.NewObservation(request.PID, stamp)

	result.System = &platform.SystemInfo{
		ObservedAt:           stamp,
		Hostname:             "test-host",
		OS:                   "windows",
		Architecture:         "amd64",
		LogicalCPUsAvailable: 8,
		GoVersion:            "go1.27.0",
		PID:                  100,
	}

	result.Process = &platform.ProcessInfo{
		ObservedAt: stamp,
		PID:        request.PID,
		Exists:     healthTestPtr(true),
		ParentPID:  healthTestPtr(200),
		Name:       healthTestPtr("reviewer"),
		StartedAt:  healthTestPtr(stamp.Add(-time.Hour)),
		ElapsedMS:  healthTestPtr(int64(3600000)),
	}

	for _, path := range request.ActivityPaths {
		result.Activity = append(
			result.Activity,
			session.ActivityObservation{
				Path:       path,
				ObservedAt: healthTestPtr(stamp),
				Provenance: session.ProvenanceObserved,
				Exists:     healthTestPtr(true),
				SizeBytes:  healthTestPtr(int64(4096)),
				ModifiedAt: healthTestPtr(stamp),
			},
		)
	}

	return result
}

func healthTestStamp() time.Time {
	return time.Date(
		2026, 12, 29, 18, 0, 0, 0, time.UTC,
	)
}

func TestSessionHealthExecuteValidation(t *testing.T) {
	tests := []struct {
		name             string
		interval         time.Duration
		help             bool
		missingCollector bool
		missingWait      bool
	}{
		{"help", 0, true, false, false},
		{"missing_collector", 0, false, true, false},
		{"missing_wait", time.Second, false, false, true},
		{"negative_interval", -time.Second, false, false, false},
		{"subsecond_interval", time.Millisecond, false, false, false},
		{"fractional_interval", 1500 * time.Millisecond, false, false, false},
		{"above_limit", 61 * time.Second, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opts := healthTestOptions(tc.interval)
			opts.help = tc.help

			var collect sessionHealthCollectFunc = func(
				request session.ObservationRequest,
			) (session.Observation, error) {
				t.Fatal("invalid execution invoked collector")
				return session.Observation{}, nil
			}

			wait := func(time.Duration) {
				t.Fatal("invalid execution invoked wait")
			}

			if tc.missingCollector {
				collect = nil
			}

			if tc.missingWait {
				wait = nil
			}

			got, err := executeSessionHealth(
				opts, collect, wait,
			)

			if err == nil {
				t.Fatal("invalid execution accepted")
			}

			if got.First != nil ||
				got.Second != nil ||
				got.Comparison != nil ||
				got.RequestedPID != 1234 {
				t.Fatalf("unexpected result: %+v", got)
			}
		})
	}
}

func TestSessionHealthExecuteSuccess(t *testing.T) {
	t.Run("single_observation", func(t *testing.T) {
		calls := 0

		got, err := executeSessionHealth(
			healthTestOptions(0),
			func(request session.ObservationRequest) (
				session.Observation, error,
			) {
				calls++
				return healthTestObservation(
					request, healthTestStamp(),
				), nil
			},
			nil,
		)

		if err != nil ||
			calls != 1 ||
			got.First == nil ||
			got.Second != nil ||
			got.Comparison != nil ||
			got.IntervalMS != nil ||
			len(got.Issues) != 0 {
			t.Fatalf("unexpected result: %+v, %v", got, err)
		}
	})

	t.Run("single_never_waits", func(t *testing.T) {
		_, err := executeSessionHealth(
			healthTestOptions(0),
			func(request session.ObservationRequest) (
				session.Observation, error,
			) {
				return healthTestObservation(
					request, healthTestStamp(),
				), nil
			},
			func(time.Duration) {
				t.Fatal("single observation waited")
			},
		)

		if err != nil {
			t.Fatal(err)
		}
	})

	intervals := []struct {
		name  string
		value time.Duration
	}{
		{"minimum_interval", time.Second},
		{"normal_interval", 5 * time.Second},
		{"maximum_interval", time.Minute},
	}

	for _, tc := range intervals {
		t.Run(tc.name, func(t *testing.T) {
			order := []string{}
			stamp := healthTestStamp()
			calls := 0

			got, err := executeSessionHealth(
				healthTestOptions(tc.value),
				func(request session.ObservationRequest) (
					session.Observation, error,
				) {
					calls++
					order = append(order, "collect")

					result := healthTestObservation(
						request, stamp,
					)

					result.Process.StartedAt =
						healthTestPtr(
							healthTestStamp().Add(-time.Hour),
						)

					return result, nil
				},
				func(delay time.Duration) {
					order = append(order, "wait")

					if delay != tc.value {
						t.Fatalf("incorrect delay: %v", delay)
					}

					stamp = stamp.Add(delay)
				},
			)

			if err != nil ||
				calls != 2 ||
				got.First == nil ||
				got.Second == nil ||
				got.Comparison == nil ||
				got.IntervalMS == nil ||
				*got.IntervalMS != tc.value.Milliseconds() ||
				len(got.Issues) != 0 {
				t.Fatalf("unexpected result: %+v, %v", got, err)
			}

			if !reflect.DeepEqual(
				order,
				[]string{"collect", "wait", "collect"},
			) {
				t.Fatalf("incorrect execution order: %v", order)
			}

			if !got.Second.ObservedAt.After(
				got.First.ObservedAt,
			) {
				t.Fatal("observation timestamps not preserved")
			}

			expected := session.CompareObservations(
				*got.First,
				*got.Second,
				session.ComparisonContext{
					CommonExecutionContext: true,
				},
			)

			if !reflect.DeepEqual(*got.Comparison, expected) {
				t.Fatal("comparison result differs from aggregator")
			}
		})
	}
}

func TestSessionHealthExecuteFailures(t *testing.T) {
	tests := []struct {
		name          string
		interval      time.Duration
		failAt        int
		expectedCalls int
		expectedWaits int
		expectedCode  string
	}{
		{
			"single_collection_failure",
			0, 1, 1, 0,
			"first_observation_failed",
		},
		{
			"first_collection_failure",
			time.Second, 1, 1, 0,
			"first_observation_failed",
		},
		{
			"second_collection_failure",
			time.Second, 2, 2, 1,
			"second_observation_failed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			calls, waits := 0, 0

			got, err := executeSessionHealth(
				healthTestOptions(tc.interval),
				func(request session.ObservationRequest) (
					session.Observation, error,
				) {
					calls++

					if calls == tc.failAt {
						return session.Observation{},
							errors.New("injected collection failure")
					}

					return healthTestObservation(
						request, healthTestStamp(),
					), nil
				},
				func(time.Duration) {
					waits++
				},
			)

			if err != nil ||
				calls != tc.expectedCalls ||
				waits != tc.expectedWaits ||
				got.Second != nil ||
				got.Comparison != nil ||
				len(got.Issues) != 1 {
				t.Fatalf("unexpected result: %+v, %v", got, err)
			}

			issue := got.Issues[0]

			if issue.Source != "session_health_execution" ||
				issue.Code != tc.expectedCode ||
				issue.Message != "injected collection failure" {
				t.Fatalf("incorrect issue: %+v", issue)
			}

			if (got.First != nil) != (tc.failAt == 2) {
				t.Fatal("first observation preservation failure")
			}
		})
	}

	t.Run("partial_first_continues", func(t *testing.T) {
		calls, waits := 0, 0

		got, err := executeSessionHealth(
			healthTestOptions(time.Second),
			func(request session.ObservationRequest) (
				session.Observation, error,
			) {
				calls++

				result := healthTestObservation(
					request,
					healthTestStamp().Add(
						time.Duration(calls)*time.Second,
					),
				)

				if calls == 1 {
					result.Process = nil
					result.Issues = append(
						result.Issues,
						session.ObservationIssue{
							Source:  "process",
							Code:    "injected_partial",
							Message: "process unavailable",
						},
					)
				}

				return result, nil
			},
			func(time.Duration) {
				waits++
			},
		)

		if err != nil ||
			calls != 2 ||
			waits != 1 ||
			got.First == nil ||
			got.Second == nil ||
			got.Comparison == nil ||
			got.First.Process != nil ||
			len(got.First.Issues) != 1 {
			t.Fatalf("partial observation lost: %+v, %v", got, err)
		}
	})

	t.Run("incompatible_context_preserved", func(t *testing.T) {
		calls := 0

		got, err := executeSessionHealth(
			healthTestOptions(time.Second),
			func(request session.ObservationRequest) (
				session.Observation, error,
			) {
				calls++

				result := healthTestObservation(
					request,
					healthTestStamp().Add(
						time.Duration(calls)*time.Second,
					),
				)

				if calls == 2 {
					result.System.Hostname = "different-host"
				}

				return result, nil
			},
			func(time.Duration) {},
		)

		if err != nil ||
			got.First == nil ||
			got.Second == nil ||
			got.Comparison == nil {
			t.Fatalf("observations lost: %+v, %v", got, err)
		}

		expected := session.CompareObservations(
			*got.First,
			*got.Second,
			session.ComparisonContext{
				CommonExecutionContext: true,
			},
		)

		if !reflect.DeepEqual(*got.Comparison, expected) {
			t.Fatal("aggregator rejection not preserved")
		}
	})
}

func TestSessionHealthExecuteContract(t *testing.T) {
	t.Run("request_storage_isolation", func(t *testing.T) {
		opts := healthTestOptions(time.Second)
		calls := 0

		_, err := executeSessionHealth(
			opts,
			func(request session.ObservationRequest) (
				session.Observation, error,
			) {
				calls++

				if request.PID != 1234 ||
					len(request.ActivityPaths) != 1 ||
					request.ActivityPaths[0] != "reviewer.log" {
					t.Fatalf("incorrect request: %+v", request)
				}

				result := healthTestObservation(
					request,
					healthTestStamp().Add(
						time.Duration(calls)*time.Second,
					),
				)

				request.ActivityPaths[0] = "changed.log"

				return result, nil
			},
			func(time.Duration) {},
		)

		if err != nil ||
			calls != 2 ||
			opts.request.ActivityPaths[0] != "reviewer.log" {
			t.Fatal("request storage isolation failed")
		}
	})

	t.Run("deterministic_result", func(t *testing.T) {
		run := func() sessionHealthExecution {
			calls := 0

			got, err := executeSessionHealth(
				healthTestOptions(time.Second),
				func(request session.ObservationRequest) (
					session.Observation, error,
				) {
					calls++

					return healthTestObservation(
						request,
						healthTestStamp().Add(
							time.Duration(calls)*time.Second,
						),
					), nil
				},
				func(time.Duration) {},
			)

			if err != nil {
				t.Fatal(err)
			}

			return got
		}

		if !reflect.DeepEqual(run(), run()) {
			t.Fatal("execution result is not deterministic")
		}
	})

	t.Run("json_null_and_empty_contract", func(t *testing.T) {
		got, err := executeSessionHealth(
			healthTestOptions(0),
			func(request session.ObservationRequest) (
				session.Observation, error,
			) {
				return healthTestObservation(
					request, healthTestStamp(),
				), nil
			},
			nil,
		)

		if err != nil {
			t.Fatal(err)
		}

		encoded, err := json.Marshal(got)

		if err != nil {
			t.Fatal(err)
		}

		var fields map[string]json.RawMessage

		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}

		expected := map[string]string{
			"requested_pid": "1234",
			"interval_ms":   "null",
			"second":        "null",
			"comparison":    "null",
			"issues":        "[]",
		}

		for key, value := range expected {
			if string(fields[key]) != value {
				t.Fatalf(
					"field %s: got %s, want %s",
					key, fields[key], value,
				)
			}
		}

		if len(fields["first"]) == 0 ||
			string(fields["first"]) == "null" {
			t.Fatal("first observation missing")
		}
	})
}
