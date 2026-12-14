package main

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/api/group"
)

func TestReplyProbeQuotaNeedsBothDestinationsAndBoundaryError(t *testing.T) {
	for _, quota := range []int{5, 50} {
		probe := replyProbe{id: "sample", quota: quota}
		for i := 0; i <= quota; i++ {
			scene := i % 2
			click := strconv.Itoa(i)
			phase, notice := probe.reserve(openIDFingerprint(probe.id), click, time.Minute, scene)
			if notice != "" || probe.attempts != i+1 {
				t.Fatalf("attempt %d: %s", i+1, notice)
			}
			if _, notice := probe.reserve(openIDFingerprint(probe.id), "overlap", time.Minute, scene); notice == "" {
				t.Fatal("accepted overlapping request on the same source")
			}
			if i < quota {
				probe.finish(scene, phase, nil)
				if _, notice := probe.reserve(openIDFingerprint(probe.id), click, time.Minute, scene); notice == "" {
					t.Fatal("re-delivered button event sent another reply")
				}
			} else {
				probe.finish(scene, phase, &api.APIError{Code: 40034128})
			}
		}
		if !probe.stopped || !strings.HasPrefix(probe.last, "通过") {
			t.Fatalf("quota %d: %+v", quota, probe)
		}
	}
	probe := replyProbe{quota: 5, accepted: [2]int{5, 0}}
	probe.finish(0, 0, &api.APIError{Code: 40034128})
	if strings.HasPrefix(probe.last, "通过") {
		t.Fatal("a group-only run cannot prove the shared quota")
	}
}

func TestReplyProbeWindowChecksBothPathsWithoutRepeating(t *testing.T) {
	probe := replyProbe{id: "sample"}
	key := openIDFingerprint(probe.id)
	if _, notice := probe.reserve(key, "early", 5*time.Minute, 0); notice == "" {
		t.Fatal("accepted a request outside the chosen boundary window")
	}
	for _, age := range []time.Duration{59 * time.Minute, 61 * time.Minute} {
		for scene := 0; scene < 2; scene++ {
			click := age.String() + strconv.Itoa(scene)
			phase, notice := probe.reserve(key, click, age, scene)
			if notice != "" {
				t.Fatal(notice)
			}
			var err error
			if age > time.Hour {
				err = &api.APIError{Code: 40034005}
			}
			probe.finish(scene, phase, err)
			if _, notice := probe.reserve(key, click+"another", age, scene); notice == "" {
				t.Fatal("accepted a second request for the same window and destination")
			}
		}
	}
	for scene := range probe.accepted {
		if probe.accepted[scene] != 1 || !strings.Contains(probe.windowNote[1][scene], "40034005") {
			t.Fatalf("missing in-window success or post-expiry evidence: %+v", probe)
		}
	}
}

func TestAnnouncementPagesUseOriginalCursorAndCheckContentOrder(t *testing.T) {
	const cursor = "opaque+/next"
	var requests []string
	fetch := func(got string) (*group.AnnouncementPage, error) {
		requests = append(requests, got)
		switch got {
		case "":
			return &group.AnnouncementPage{NextCursor: cursor, Announces: []group.Announcement{
				{Type: group.AnnouncementInstruction},
				{Type: group.AnnouncementNotice, PublishTime: "2026-12-15T02:00:00+08:00"},
			}}, nil
		case cursor:
			return &group.AnnouncementPage{Announces: []group.Announcement{
				{Type: group.AnnouncementNotice, PublishTime: "2026-12-14T17:30:00Z"},
			}}, nil
		default:
			return nil, errors.New("unknown cursor")
		}
	}
	text, err := checkAnnouncementPages(fetch)
	if err != nil || len(requests) != 2 || requests[0] != "" || requests[1] != cursor ||
		!strings.Contains(text, "2 条公告、1 条入群须知") || !strings.Contains(text, "翻到末页") {
		t.Fatalf("unexpected paging result: %v, %s, %v", requests, text, err)
	}
}
