package models

import (
	"strings"
	"testing"
)

const sid = "0193a5c0-1234-7abc-8def-0123456789ab"

func TestFormEventValidate(t *testing.T) {
	cases := []struct {
		name string
		ev   FormEvent
		ok   bool
	}{
		{"view", FormEvent{sid, "view", ""}, true},
		{"start", FormEvent{sid, "start", ""}, true},
		{"step", FormEvent{sid, "step", "p1:q1"}, true},
		{"step empty key", FormEvent{sid, "step", ""}, true},
		{"step 100", FormEvent{sid, "step", strings.Repeat("a", 100)}, true},
		{"step 101", FormEvent{sid, "step", strings.Repeat("a", 101)}, false},
		{"bad kind", FormEvent{sid, "click", ""}, false},
		{"empty kind", FormEvent{sid, "", ""}, false},
		{"bad uuid", FormEvent{"abc", "view", ""}, false},
		{"empty uuid", FormEvent{"", "view", ""}, false},
		{"nul key", FormEvent{sid, "step", "a\x00b"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := c.ev.Validate(); (err == nil) != c.ok {
				t.Fatalf("err=%v, want ok=%v", err, c.ok)
			}
		})
	}
}

func TestViewStartDropStepKey(t *testing.T) {
	e := FormEvent{strings.ToUpper(sid), "view", "junk"}
	if err := e.Validate(); err != nil || e.StepKey != "" || e.SessionID != sid {
		t.Fatalf("got %+v err=%v", e, err)
	}
}

func TestAnalyticsDays(t *testing.T) {
	for in, want := range map[string]int{"": 30, "7": 7, "30": 30, "90": 90} {
		if got, ok := AnalyticsDays(in); !ok || got != want {
			t.Errorf("%q: got %d %v", in, got, ok)
		}
	}
	for _, in := range []string{"0", "1", "-7", "abc", "365"} {
		if _, ok := AnalyticsDays(in); ok {
			t.Errorf("%q should be invalid", in)
		}
	}
}

func TestBuildAnalytics(t *testing.T) {
	a := BuildAnalytics([]EventRow{
		{"step", "b", 3}, {"view", "", 10}, {"step", "a", 5}, {"start", "", 6},
	}, 2)
	if a.Views != 10 || a.Starts != 6 || a.Submits != 2 {
		t.Fatalf("%+v", a)
	}
	if len(a.Steps) != 2 || a.Steps[0].Key != "a" || a.Steps[1].Reached != 3 {
		t.Fatalf("steps %+v", a.Steps)
	}
	if e := BuildAnalytics(nil, 0); e.Steps == nil {
		t.Fatal("steps must be non-nil")
	}
}
