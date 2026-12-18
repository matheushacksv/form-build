package models

import (
	"strings"
	"testing"
)

func TestValidateSettings(t *testing.T) {
	if got := ValidateSettings(Settings{Layout: "one_per_screen", NextLabel: strings.Repeat("a", 40)}); len(got) != 0 {
		t.Fatalf("valid settings: %v", got)
	}
	got := ValidateSettings(Settings{Layout: "bad", NextLabel: strings.Repeat("é", 41), BackLabel: strings.Repeat("x", 41), SubmitLabel: strings.Repeat("z", 41)})
	if len(got) != 4 {
		t.Fatalf("expected four problems, got %v", got)
	}
	for _, want := range []string{"settings.layout:", "settings.next_label:", "settings.back_label:", "settings.submit_label:"} {
		found := false
		for _, problem := range got {
			if strings.HasPrefix(problem, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("missing %s in %v", want, got)
		}
	}
}

func TestValidateSettingsTrustText(t *testing.T) {
	if got := ValidateSettings(Settings{TrustText: strings.Repeat("é", 160)}); len(got) != 0 {
		t.Fatalf("160 chars should pass, got %v", got)
	}
	got := ValidateSettings(Settings{TrustText: strings.Repeat("é", 161)})
	if len(got) != 1 || got[0] != "settings.trust_text: must be at most 160 characters" {
		t.Fatalf("got %v", got)
	}
}

func TestValidateSettingsScoring(t *testing.T) {
	if got := ValidateSettings(Settings{Scoring: &Scoring{Warm: -100000, Hot: 100000}}); len(got) != 0 {
		t.Fatalf("boundary values should pass: %v", got)
	}
	got := ValidateSettings(Settings{Scoring: &Scoring{Warm: -100001, Hot: -100001}})
	want := []string{"settings.scoring.warm: must be between -100000 and 100000", "settings.scoring.hot: must be between -100000 and 100000", "settings.scoring.hot: must be greater than warm"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %v, want %v", got, want)
	}
}
