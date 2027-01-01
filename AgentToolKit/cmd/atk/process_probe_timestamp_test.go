package main

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/platform"
	"agentfoundry.local/agenttoolkit/internal/report"
)

func TestProcessProbeTimestampSeverity(t *testing.T) {
	observed := time.Date(
		2026, 12, 29, 17, 30, 0, 0, time.UTC,
	)

	present := true
	absent := false
	parent := 100
	name := "example"
	started := observed.Add(-time.Minute)
	elapsed := int64(60000)

	complete := platform.ProcessInfo{
		ObservedAt: observed,
		PID:        1234,
		Exists:     &present,
		ParentPID:  &parent,
		Name:       &name,
		StartedAt:  &started,
		ElapsedMS:  &elapsed,
	}

	missing := complete
	missing.ElapsedMS = nil

	notPresent := complete
	notPresent.Exists = &absent

	unknown := complete
	unknown.Exists = nil

	foreign := complete
	foreign.PID = 4343

	cleanupErr := errors.New("cleanup failed")
	collectionErr := errors.New("collection failed")

	cases := []struct {
		name           string
		info           platform.ProcessInfo
		err            error
		originalStatus report.Status
		fallbackStatus report.Status
	}{
		{
			name:           "confirmed_absence",
			info:           notPresent,
			originalStatus: report.StatusOK,
			fallbackStatus: report.StatusPartial,
		},
		{
			name:           "existing_partial_metadata",
			info:           missing,
			originalStatus: report.StatusPartial,
			fallbackStatus: report.StatusPartial,
		},
		{
			name:           "existing_cleanup_failure",
			info:           complete,
			err:            cleanupErr,
			originalStatus: report.StatusPartial,
			fallbackStatus: report.StatusPartial,
		},
		{
			name:           "unknown_without_error",
			info:           unknown,
			originalStatus: report.StatusError,
			fallbackStatus: report.StatusError,
		},
		{
			name:           "unknown_with_error",
			info:           unknown,
			err:            collectionErr,
			originalStatus: report.StatusError,
			fallbackStatus: report.StatusError,
		},
		{
			name:           "foreign_identity_with_error",
			info:           foreign,
			err:            collectionErr,
			originalStatus: report.StatusError,
			fallbackStatus: report.StatusError,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			original := buildProcessReport(
				1234, tc.info, tc.err,
			)

			if original.Status != tc.originalStatus {
				t.Fatalf(
					"original status = %v; want %v",
					original.Status, tc.originalStatus,
				)
			}

			info := tc.info
			info.ObservedAt = time.Time{}

			got := buildProcessReport(
				1234, info, tc.err,
			)

			if got.Status != tc.fallbackStatus {
				t.Fatalf(
					"fallback status = %v; want %v",
					got.Status, tc.fallbackStatus,
				)
			}

			if got.ObservedAt.IsZero() ||
				got.ObservedAt.Location() != time.UTC {
				t.Fatal("invalid fallback timestamp")
			}

			if !reflect.DeepEqual(got.Data, original.Data) {
				t.Fatal("fallback changed process observations")
			}

			if len(got.Issues) != len(original.Issues)+1 {
				t.Fatalf(
					"issues = %+v; expected one additional issue",
					got.Issues,
				)
			}

			for i, issue := range original.Issues {
				if !reflect.DeepEqual(got.Issues[i], issue) {
					t.Fatalf(
						"existing diagnostic changed at index %d",
						i,
					)
				}
			}

			last := got.Issues[len(got.Issues)-1]

			if last.Code != "observation_timestamp_unavailable" ||
				last.Field != "observed_at" ||
				last.Message != "Collector observation timestamp unavailable; report-generation time substituted" {
				t.Fatalf(
					"incorrect timestamp diagnostic: %+v",
					last,
				)
			}
		})
	}
}
