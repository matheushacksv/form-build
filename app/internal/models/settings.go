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
}

// ValidateSettings returns problems as "settings.<field>: <message>".
func ValidateSettings(s Settings) []string {
	var problems []string
	if s.Layout != "" && s.Layout != "one_per_screen" {
		problems = append(problems, "settings.layout: must be empty or one_per_screen")
	}
	for _, item := range []struct{ field, value string }{{"next_label", s.NextLabel}, {"back_label", s.BackLabel}, {"submit_label", s.SubmitLabel}} {
		if len([]rune(item.value)) > 40 {
			problems = append(problems, "settings."+item.field+": must be at most 40 characters")
		}
	}
	return problems
}
