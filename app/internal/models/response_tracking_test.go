package models

import (
	"strings"
	"testing"
)

func TestSanitizeTracking(t *testing.T) {
	got := SanitizeTracking(map[string]any{
		"event_id":         "4f1c2b9e-1a2b-4c3d-8e9f-0a1b2c3d4e5f",
		"fbp":              " fb.1.1700000000000.123456789 ",
		"fbc":              "fb.1.1700000000000.IwAR123",
		"event_source_url": "https://forms.example.com/f/abc?utm_source=meta",
		"other":            "dropped",
	}, "203.0.113.7", "Mozilla/5.0")
	want := map[string]string{
		"event_id":          "4f1c2b9e-1a2b-4c3d-8e9f-0a1b2c3d4e5f",
		"fbp":               "fb.1.1700000000000.123456789",
		"fbc":               "fb.1.1700000000000.IwAR123",
		"event_source_url":  "https://forms.example.com/f/abc?utm_source=meta",
		"client_ip":         "203.0.113.7",
		"client_user_agent": "Mozilla/5.0",
	}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

func TestSanitizeTrackingDropsBadValues(t *testing.T) {
	got := SanitizeTracking(map[string]any{
		"event_id":         "<script>",
		"fbp":              strings.Repeat("x", 201),
		"event_source_url": "javascript:alert(1)",
		"fbc":              42,
	}, "203.0.113.7", "UA")
	if got != nil {
		t.Fatalf("want nil (nothing usable, so no IP stored), got %v", got)
	}
	if SanitizeTracking(nil, "203.0.113.7", "UA") != nil {
		t.Fatal("no tracking object must not store the IP")
	}
}
