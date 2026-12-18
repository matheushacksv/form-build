package models

// Settings controls navigation and button texts of the public form.
type Settings struct {
	// Layout: "" (default) shows a page at a time; "one_per_screen" shows one
	// question at a time (still respecting page conditions).
	Layout       string `json:"layout,omitempty"`
	NextLabel    string `json:"next_label,omitempty"`
	BackLabel    string `json:"back_label,omitempty"`
	SubmitLabel  string `json:"submit_label,omitempty"`
	HideProgress bool   `json:"hide_progress,omitempty"`
	// ProgressStyle: "" (bar), "runner" (ProgressEmoji walks to the finish) or "piggy".
	ProgressStyle   string `json:"progress_style,omitempty"`
	ProgressEmoji   string `json:"progress_emoji,omitempty"`
	ProgressPhrases bool   `json:"progress_phrases,omitempty"`
	// Trust badge under the submit button ("Seus dados estão seguros…"): shown
	// unless HideTrustBadge; TrustText replaces the default sentence.
	HideTrustBadge bool   `json:"hide_trust_badge,omitempty"`
	TrustText      string `json:"trust_text,omitempty"`
	// Scoring turns lead scoring on; nil means off.
	Scoring *Scoring `json:"scoring,omitempty"`
}

// ValidateSettings returns problems as "settings.<field>: <message>".
func ValidateSettings(s Settings) []string {
	var problems []string
	if s.Scoring != nil {
		if s.Scoring.Warm < -100000 || s.Scoring.Warm > 100000 {
			problems = append(problems, "settings.scoring.warm: must be between -100000 and 100000")
		}
		if s.Scoring.Hot < -100000 || s.Scoring.Hot > 100000 {
			problems = append(problems, "settings.scoring.hot: must be between -100000 and 100000")
		}
		if s.Scoring.Hot <= s.Scoring.Warm {
			problems = append(problems, "settings.scoring.hot: must be greater than warm")
		}
	}
	if s.ProgressStyle != "" && s.ProgressStyle != "runner" && s.ProgressStyle != "piggy" {
		problems = append(problems, "settings.progress_style: must be empty, runner or piggy")
	}
	if len([]rune(s.ProgressEmoji)) > 16 {
		problems = append(problems, "settings.progress_emoji: must be at most 16 characters")
	}
	if s.Layout != "" && s.Layout != "one_per_screen" {
		problems = append(problems, "settings.layout: must be empty or one_per_screen")
	}
	for _, item := range []struct{ field, value string }{{"next_label", s.NextLabel}, {"back_label", s.BackLabel}, {"submit_label", s.SubmitLabel}} {
		if len([]rune(item.value)) > 40 {
			problems = append(problems, "settings."+item.field+": must be at most 40 characters")
		}
	}
	if len([]rune(s.TrustText)) > 160 {
		problems = append(problems, "settings.trust_text: must be at most 160 characters")
	}
	return problems
}
