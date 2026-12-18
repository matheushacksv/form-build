package models

func validateEffect(e *Effect, path string, add func(string, string, ...any)) {
	if e == nil {
		return
	}
	switch e.Kind {
	case "money", "emoji", "confetti", "fireworks":
	default:
		add(path+".kind", "unknown effect %q", e.Kind)
	}
	if e.Kind == "emoji" {
		if e.Emoji == "" {
			add(path+".emoji", "is required")
		}
		if len([]rune(e.Emoji)) > 16 {
			add(path+".emoji", "must be at most 16 characters")
		}
	} else if e.Emoji != "" {
		add(path+".emoji", "only allowed for emoji")
	}
}

// Effect is a short full-screen animation: played when an option is picked, when a
// stage opens or on the final screen.
type Effect struct {
	Kind  string `json:"kind"`            // "money", "emoji", "confetti" or "fireworks"
	Emoji string `json:"emoji,omitempty"` // kind "emoji" only
}
