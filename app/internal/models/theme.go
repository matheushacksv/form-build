package models

// Theme customizes how the public form looks. The zero value is the default look.
type Theme struct {
	PrimaryColor    string `json:"primary_color,omitempty"`    // "#RRGGBB"
	BackgroundColor string `json:"background_color,omitempty"` // "#RRGGBB"
	Font            string `json:"font,omitempty"`             // one of a fixed list
	Radius          string `json:"radius,omitempty"`           // corner rounding preset
	// LogoURL and CoverURL accept an http(s) link or an uploaded file ("/files/<id>").
	LogoURL  string `json:"logo_url,omitempty"`
	CoverURL string `json:"cover_url,omitempty"`
}

// Welcome is an optional screen shown before the first question.
type Welcome struct {
	Enabled     bool   `json:"enabled,omitempty"`
	Title       string `json:"title,omitempty"`
	Message     string `json:"message,omitempty"`
	ImageURL    string `json:"image_url,omitempty"` // http(s) link or "/files/<id>"
	ButtonLabel string `json:"button_label,omitempty"`
}

// ValidateTheme returns problems as "theme.<field>: <message>".
// TODO(worker A): implement.
func ValidateTheme(t Theme) []string { return nil }

// ValidateWelcome returns problems as "welcome.<field>: <message>".
// TODO(worker A): implement.
func ValidateWelcome(w Welcome) []string { return nil }
