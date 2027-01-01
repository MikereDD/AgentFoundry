package main

import (
	"errors"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/platform"
	"agentfoundry.local/agenttoolkit/internal/report"
)

func TestProcessProbeClassification(t *testing.T) {
	observed := time.Date(
		2026, 12, 29, 17, 30, 0, 0, time.UTC,
	)

	started := observed.Add(-90 * time.Second)
	present := true
	absent := false
	parent := 100
	name := "example"
	elapsed := int64(90000)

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
	missing.StartedAt = nil
	missing.ElapsedMS = nil

	foreign := complete
	foreign.PID = 4343

	unknown := complete
	unknown.Exists = nil

	notPresent := complete
	notPresent.Exists = &absent

	cleanupErr := errors.New("cleanup failed")
	timingErr := errors.New("timing unavailable")

	cases := []struct {
		name            string
		info            platform.ProcessInfo
		err             error
		status          report.Status
		exists          *bool
		issues          int
		issueCode       string
		discardMetadata bool
	}{
		{
			name:   "complete",
			info:   complete,
			status: report.StatusOK,
			exists: &present,
		},
		{
			name:            "confirmed_absence",
			info:            notPresent,
			status:          report.StatusOK,
			exists:          &absent,
			discardMetadata: true,
		},
		{
			name:      "missing_metadata",
			info:      missing,
			status:    report.StatusPartial,
			exists:    &present,
			issues:    2,
			issueCode: "unavailable",
		},
		{
			name:      "complete_with_cleanup_failure",
			info:      complete,
			err:       cleanupErr,
			status:    report.StatusPartial,
			exists:    &present,
			issues:    1,
			issueCode: "collection_incomplete",
		},
		{
			name:            "absence_with_cleanup_failure",
			info:            notPresent,
			err:             cleanupErr,
			status:          report.StatusPartial,
			exists:          &absent,
			issues:          1,
			issueCode:       "collection_incomplete",
			discardMetadata: true,
		},
		{
			name:      "partial_with_collection_failure",
			info:      missing,
			err:       timingErr,
			status:    report.StatusPartial,
			exists:    &present,
			issues:    3,
			issueCode: "collection_incomplete",
		},
		{
			name:            "unknown_without_error",
			info:            unknown,
			status:          report.StatusError,
			issues:          1,
			issueCode:       "collection_failed",
			discardMetadata: true,
		},
		{
			name:            "unknown_with_error",
			info:            unknown,
			err:             timingErr,
			status:          report.StatusError,
			issues:          1,
			issueCode:       "collection_failed",
			discardMetadata: true,
		},
		{
			name:            "foreign_identity",
			info:            foreign,
			status:          report.StatusError,
			issues:          1,
			issueCode:       "identity_mismatch",
			discardMetadata: true,
		},
		{
			name:            "foreign_identity_with_error",
			info:            foreign,
			err:             cleanupErr,
			status:          report.StatusError,
			issues:          2,
			issueCode:       "identity_mismatch",
			discardMetadata: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := buildProcessReport(1234, tc.info, tc.err)

			if got.Status != tc.status {
				t.Fatalf("status = %v; want %v",
					got.Status, tc.status)
			}

			if got.Data == nil || got.Data.PID != 1234 {
				t.Fatal("requested PID not preserved")
			}

			if !got.ObservedAt.Equal(observed) {
				t.Fatal("observation timestamp changed")
			}

			if got.ObservedAt.Location() != time.UTC {
				t.Fatal("observation timestamp is not UTC")
			}

			if tc.exists == nil {
				if got.Data.Exists != nil {
					t.Fatal("unknown existence was fabricated")
				}
			} else {
				if got.Data.Exists == nil ||
					*got.Data.Exists != *tc.exists {
					t.Fatal("existence observation changed")
				}
			}

			if got.Issues == nil ||
				len(got.Issues) != tc.issues {
				t.Fatalf("issues = %+v; want %d",
					got.Issues, tc.issues)
			}

			if tc.issueCode != "" {
				found := false

				for _, issue := range got.Issues {
					if issue.Code == tc.issueCode {
						found = true
					}
				}

				if !found {
					t.Fatalf("missing issue code %q",
						tc.issueCode)
				}
			}

			if tc.discardMetadata {
				if got.Data.ParentPID != nil ||
					got.Data.Name != nil ||
					got.Data.StartedAt != nil ||
					got.Data.ElapsedMS != nil {
					t.Fatal("invalid metadata was retained")
				}
			} else {
				if got.Data.ParentPID == nil ||
					*got.Data.ParentPID != parent ||
					got.Data.Name == nil ||
					*got.Data.Name != name {
					t.Fatal("valid metadata was not preserved")
				}

				if tc.info.StartedAt == nil {
					if got.Data.StartedAt != nil ||
						got.Data.ElapsedMS != nil {
						t.Fatal("unavailable timing was fabricated")
					}
				} else {
					if got.Data.StartedAt == nil ||
						!got.Data.StartedAt.Equal(started) ||
						got.Data.ElapsedMS == nil ||
						*got.Data.ElapsedMS != elapsed {
						t.Fatal("valid timing was not preserved")
					}
				}
			}

			if tc.err != nil {
				found := false

				for _, issue := range got.Issues {
					if issue.Message == tc.err.Error() {
						found = true
					}
				}

				if !found {
					t.Fatal("collection diagnostic lost")
				}
			}
		})
	}

	t.Run("missing_observation_timestamp", func(t *testing.T) {
		info := complete
		info.ObservedAt = time.Time{}

		before := time.Now().UTC()
		got := buildProcessReport(1234, info, nil)
		after := time.Now().UTC()

		if got.ObservedAt.Before(before) ||
			got.ObservedAt.After(after) {
			t.Fatal("fallback timestamp outside reporting interval")
		}

		if got.Data == nil ||
			got.Data.PID != 1234 ||
			got.Data.Exists == nil ||
			!*got.Data.Exists {
			t.Fatal("valid process observation lost")
		}

		found := false

		for _, issue := range got.Issues {
			if issue.Code == "observation_timestamp_unavailable" &&
				issue.Field == "observed_at" {
				found = true
			}
		}

		if got.Status != report.StatusPartial || !found {
			t.Errorf(
				"TIMESTAMP_PROVENANCE: fallback must be partial and explicitly identified; status=%v issues=%+v",
				got.Status, got.Issues,
			)
		}
	})
}
