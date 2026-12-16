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
// TODO(worker B): implement.
func ValidateSettings(s Settings) []string { return nil }
