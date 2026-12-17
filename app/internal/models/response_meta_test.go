package models

import (
	"reflect"
	"strings"
	"testing"
)

func TestSanitizeMeta(t *testing.T) {
	long := strings.Repeat("é", 600)
	got := SanitizeMeta(map[string]any{
		"utm_source":   "  ig ",
		"utm_medium":   "   ",
		"utm_campaign": 5,
		"utm_term":     nil,
		"gclid":        long,
		"foo":          "bar",
		"referrer":     "https://a.com/",
	})
	if len([]rune(got["gclid"])) != 500 {
		t.Fatalf("gclid len = %d", len([]rune(got["gclid"])))
	}
	delete(got, "gclid")
	want := map[string]string{"utm_source": "ig", "referrer": "https://a.com/"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestSanitizeMetaBadInput(t *testing.T) {
	for _, in := range []any{nil, "x", 3, []any{"a"}, map[string]any{}} {
		got := SanitizeMeta(in)
		if got == nil || len(got) != 0 {
			t.Fatalf("%v -> %v", in, got)
		}
	}
}
