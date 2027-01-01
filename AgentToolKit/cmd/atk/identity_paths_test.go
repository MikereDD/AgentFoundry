package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/report"
	"agentfoundry.local/agenttoolkit/internal/session"
)

func TestC03PathArguments(t *testing.T) {
	for _, path := range []string{"id-\xfe", "id-\xff", "id-\ufffd", "id-Ω日本", "id-é", "id-e\u0301"} {
		t.Run(fmt.Sprintf("%x", path), func(t *testing.T) {
			valid := path != "id-\xfe" && path != "id-\xff"
			opts, err := parseSessionHealthArgs([]string{"--pid", "1234", "--activity-path", path})
			if (err == nil) != valid {
				t.Fatalf("path acceptance: valid=%v err=%v", valid, err)
			}
			if valid && opts.request.ActivityPaths[0] != path {
				t.Fatal("path changed")
			}
			telemetryOpts, err := parseTelemetryArgs([]string{"--adapter", "codex", "--source", path + ".jsonl"})
			if (err == nil) != valid {
				t.Fatalf("telemetry path acceptance: valid=%v err=%v", valid, err)
			}
			if valid && telemetryOpts.request.Target != path+".jsonl" {
				t.Fatal("telemetry path changed")
			}
			if !valid {
				for _, jsonOutput := range []bool{false, true} {
					args := []string{"--pid", "1234", "--activity-path", path}
					if jsonOutput {
						args = append(args, "--json")
					}
					var out, diagnostic bytes.Buffer
					calls := 0
					code := runSessionHealthWithDependencies(args, &out, &diagnostic, func(r session.ObservationRequest) (session.Observation, error) {
						calls++
						return healthTestObservation(r, healthTestStamp()), nil
					}, func(time.Duration) {}, healthTestStamp)
					if code != 2 || calls != 0 || out.Len() != 0 || !strings.Contains(diagnostic.String(), "UTF-8") {
						t.Fatalf("unsafe acceptance: exit=%d calls=%d out=%q diagnostic=%q", code, calls, out.String(), diagnostic.String())
					}
				}
			}
		})
	}
}

func TestC03ValidComparisonLabels(t *testing.T) {
	paths := []string{"id-\ufffd", "id-Ω日本", "id-é", "id-e\u0301", "literal\\n", "line\nbreak"}
	for _, jsonOutput := range []bool{false, true} {
		t.Run(fmt.Sprint(jsonOutput), func(t *testing.T) {
			args := []string{"--pid", "1234", "--interval", "1s"}
			for _, path := range paths {
				args = append(args, "--activity-path", path)
			}
			if jsonOutput {
				args = append(args, "--json")
			}
			calls := 0
			var out, diagnostic bytes.Buffer
			code := runSessionHealthWithDependencies(args, &out, &diagnostic, func(r session.ObservationRequest) (session.Observation, error) {
				calls++
				return healthTestObservation(r, healthTestStamp().Add(time.Duration(calls)*time.Second)), nil
			}, func(time.Duration) {}, healthTestStamp)
			if code != 0 || calls != 2 || diagnostic.Len() != 0 {
				t.Fatalf("exit=%d calls=%d stderr=%q", code, calls, diagnostic.String())
			}
			if jsonOutput {
				var got report.Envelope[sessionHealthExecution]
				if err := json.Unmarshal(out.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if got.Data == nil || got.Data.Comparison == nil || len(got.Data.Comparison.Activity) != len(paths) {
					t.Fatal("missing comparison")
				}
				for i, path := range paths {
					if got.Data.First.Activity[i].Path != path || got.Data.Second.Activity[i].Path != path || got.Data.Comparison.Activity[i].Path != path {
						t.Fatalf("identity changed: %x", path)
					}
				}
			} else {
				for _, label := range []string{"id-\ufffd", "id-Ω日本", "id-é", "id-e\u0301", "literal\\\\n", "line\\nbreak"} {
					if !strings.Contains(out.String(), "Path: "+label+"\n") {
						t.Fatalf("missing safe exact label %q", label)
					}
				}
				if strings.Contains(out.String(), "line\nbreak") {
					t.Fatal("text safety lost")
				}
			}
		})
	}
}
