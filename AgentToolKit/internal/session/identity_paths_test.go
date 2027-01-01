package session

import (
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"time"
)

func TestC03ActivityPathBoundary(t *testing.T) {
	for _, path := range []string{"id-\xfe", "id-\xff", "id-\ufffd", "id-Ω日本", "id-é", "id-e\u0301"} {
		t.Run(fmt.Sprintf("%x", path), func(t *testing.T) {
			valid := path != "id-\xfe" && path != "id-\xff"
			calls := 0
			info, err := collectActivityWithOps(path, activityOps{
				stat: func(actual string) (fs.FileInfo, error) {
					calls++
					if actual != path {
						t.Fatal("path changed")
					}
					return activityFileInfo{size: 1, modified: time.Unix(100, 0)}, nil
				},
				now: func() time.Time { return time.Unix(200, 0) },
			})
			if valid {
				if err != nil || calls != 1 || info.Path != path {
					t.Fatalf("valid identity rejected: %+v %v", info, err)
				}
			} else if err == nil || calls != 0 || info.Path != "" || info.ObservedAt != nil || !strings.Contains(err.Error(), "UTF-8") {
				t.Fatalf("invalid identity reached collection/result: calls=%d info=%+v err=%v", calls, info, err)
			}
			f := newAggregateFixture()
			f.request.ActivityPaths = []string{path}
			observation, err := f.collector.Collect(f.request)
			if valid {
				if err != nil || len(observation.Activity) != 1 || observation.Activity[0].Path != path {
					t.Fatalf("aggregate: %+v %v", observation, err)
				}
			} else if err == nil || len(f.calls) != 0 || !strings.Contains(err.Error(), "UTF-8") {
				t.Fatalf("invalid request queried sources: calls=%v err=%v", f.calls, err)
			}
		})
	}
}
