package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"agentfoundry.local/agenttoolkit/internal/platform"
	"agentfoundry.local/agenttoolkit/internal/report"
	"agentfoundry.local/agenttoolkit/internal/session"
)

func TestC03ProcessNameReports(t *testing.T) {
	for _, name := range []string{"id-\xfe", "id-\xff", "id-\ufffd", "id-Ω日本"} {
		for _, jsonOutput := range []bool{false, true} {
			t.Run(fmt.Sprintf("%x/json_%v", name, jsonOutput), func(t *testing.T) {
				valid := name != "id-\xfe" && name != "id-\xff"
				original := healthTestObservation(session.ObservationRequest{PID: 1234}, healthTestStamp())
				original.Process.Name = &name
				before := *original.Process
				wantStatus, wantExit := report.StatusOK, 0
				if !valid {
					wantStatus, wantExit = report.StatusPartial, 1
				}
				args := []string{"--pid", "1234"}
				if jsonOutput {
					args = append(args, "--json")
				}
				var out, diagnostic bytes.Buffer
				code := runProcessProbeWithCollector(args, &out, &diagnostic, &processHandlerCollector{info: before})
				if code != wantExit || diagnostic.Len() != 0 {
					t.Fatalf("process exit=%d want=%d stderr=%q", code, wantExit, diagnostic.String())
				}
				if jsonOutput {
					var got report.Envelope[processPayload]
					if err := json.Unmarshal(out.Bytes(), &got); err != nil {
						t.Fatal(err)
					}
					if got.Status != wantStatus || got.Data == nil {
						t.Fatalf("bad process report: %+v", got)
					}
					p := got.Data
					if p.PID != before.PID || !reflect.DeepEqual(p.Exists, before.Exists) || !reflect.DeepEqual(p.ParentPID, before.ParentPID) || !reflect.DeepEqual(p.StartedAt, before.StartedAt) || !reflect.DeepEqual(p.ElapsedMS, before.ElapsedMS) {
						t.Fatal("independent process data lost")
					}
					if valid {
						if p.Name == nil || *p.Name != name {
							t.Fatal("valid name changed")
						}
					} else {
						if p.Name != nil {
							t.Fatal("invalid name exposed")
						}
						found := false
						for _, issue := range got.Issues {
							if issue.Code == "representation_loss" && issue.Field == "name" {
								found = true
							}
						}
						if !found {
							t.Fatal("field-specific name issue missing")
						}
					}
				} else if valid {
					if !strings.Contains(out.String(), "Name:         "+name+"\n") {
						t.Fatal("valid text name changed")
					}
				} else if !strings.Contains(out.String(), "Name:         unavailable\n") || !strings.Contains(out.String(), "[representation_loss] name:") || strings.Contains(out.String(), "id-\ufffd") {
					t.Fatal("name loss not explicit in process text")
				}

				out.Reset()
				diagnostic.Reset()
				collector := session.ObservationCollector{
					Now:     healthTestStamp,
					System:  func() (platform.SystemInfo, error) { return *original.System, nil },
					Process: &processHandlerCollector{info: before},
				}
				code = runSessionHealthWithDependencies(args, &out, &diagnostic, collector.Collect, func(time.Duration) {}, healthTestStamp)
				if code != wantExit || diagnostic.Len() != 0 {
					t.Fatalf("session exit=%d want=%d stderr=%q", code, wantExit, diagnostic.String())
				}
				if jsonOutput {
					var got report.Envelope[sessionHealthExecution]
					if err := json.Unmarshal(out.Bytes(), &got); err != nil {
						t.Fatal(err)
					}
					if got.Status != wantStatus || got.Data == nil || got.Data.First == nil || got.Data.First.Process == nil {
						t.Fatal("missing session observation")
					}
					p := got.Data.First.Process
					expected := before
					if !valid {
						expected.Name = nil
					}
					if !reflect.DeepEqual(*p, expected) {
						t.Fatalf("process fields changed: %+v", p)
					}
					if !valid {
						found := false
						for _, issue := range got.Data.First.Issues {
							if issue.Code == "representation_loss" && issue.Source == "process.name" {
								found = true
							}
						}
						if !found {
							t.Fatal("field-specific source diagnostic missing")
						}
						found = false
						for _, issue := range got.Issues {
							if issue.Code == "representation_loss" && issue.Field == "first.process.name" {
								found = true
							}
						}
						if !found {
							t.Fatal("field-specific envelope diagnostic missing")
						}
					}
				} else if !valid && (!strings.Contains(out.String(), "representation_loss") || !strings.Contains(out.String(), "process.name") || strings.Contains(out.String(), "id-\ufffd")) {
					t.Fatal("name loss not explicit in session text")
				}
				if !reflect.DeepEqual(*original.Process, before) {
					t.Fatal("input process was mutated")
				}
			})
		}
	}
}

type sequenceProcessCollector struct {
	infos []platform.ProcessInfo
	idx   int
}

func (c *sequenceProcessCollector) CollectProcess(int) (platform.ProcessInfo, error) {
	info := c.infos[c.idx]
	if c.idx < len(c.infos)-1 {
		c.idx++
	}
	return info, nil
}

func TestC03SessionHealthSecondObservationNameLoss(t *testing.T) {
	validName := "id-Ω日本"
	invalidName := "id-\xfe"
	t1 := healthTestStamp()
	t2 := t1.Add(time.Second)

	obs1 := healthTestObservation(session.ObservationRequest{PID: 1234}, t1)
	obs1.Process.Name = &validName
	obs2 := healthTestObservation(session.ObservationRequest{PID: 1234}, t2)
	obs2.Process.Name = &invalidName

	for _, jsonOutput := range []bool{false, true} {
		t.Run(fmt.Sprintf("json_%v", jsonOutput), func(t *testing.T) {
			args := []string{"--pid", "1234", "--interval", "1s"}
			if jsonOutput {
				args = append(args, "--json")
			}
			nowCalls := 0
			now := func() time.Time {
				nowCalls++
				if nowCalls <= 2 {
					return t1
				}
				return t2
			}
			collector := session.ObservationCollector{
				Now:    now,
				System: func() (platform.SystemInfo, error) { return *obs1.System, nil },
				Process: &sequenceProcessCollector{
					infos: []platform.ProcessInfo{*obs1.Process, *obs2.Process},
				},
			}
			var out, diagnostic bytes.Buffer
			code := runSessionHealthWithDependencies(args, &out, &diagnostic, collector.Collect, func(time.Duration) {}, now)
			if code != 1 || diagnostic.Len() != 0 {
				t.Fatalf("second-observation exit=%d want=1 stderr=%q", code, diagnostic.String())
			}
			if jsonOutput {
				var got report.Envelope[sessionHealthExecution]
				if err := json.Unmarshal(out.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if got.Status != report.StatusPartial || got.Data == nil || got.Data.First == nil || got.Data.Second == nil {
					t.Fatalf("unexpected report envelope: %+v", got)
				}
				if got.Data.First.Process.Name == nil || *got.Data.First.Process.Name != validName {
					t.Fatalf("first valid name changed: %+v", got.Data.First.Process)
				}
				if got.Data.Second.Process.Name != nil {
					t.Fatalf("second invalid name exposed: %+v", got.Data.Second.Process)
				}
				foundSource := false
				for _, issue := range got.Data.Second.Issues {
					if issue.Code == "representation_loss" && issue.Source == "process.name" {
						foundSource = true
					}
				}
				if !foundSource {
					t.Fatalf("second observation missing process.name representation_loss: %+v", got.Data.Second.Issues)
				}
				foundEnvelope := false
				for _, issue := range got.Issues {
					if issue.Code == "representation_loss" && issue.Field == "second.process.name" {
						foundEnvelope = true
					}
				}
				if !foundEnvelope {
					t.Fatalf("envelope missing second.process.name representation_loss: %+v", got.Issues)
				}
			} else {
				text := out.String()
				if !strings.Contains(text, "representation_loss") || !strings.Contains(text, "second.process.name") || strings.Contains(text, "id-\ufffd") {
					t.Fatalf("second observation name loss not explicit in text: %q", text)
				}
			}
		})
	}
}
