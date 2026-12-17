package models

import (
	"fmt"
	"regexp"
)

// ThemeFonts are the accepted Theme.Font values (empty means the default font).
// Keep in sync with FONTS in web/src/lib/theme.ts.
var ThemeFonts = []string{"inter", "nunito", "lora", "merriweather", "playfair-display", "roboto-mono"}

// ThemeRadii are the accepted Theme.Radius values (empty means the default).
var ThemeRadii = []string{"none", "small", "medium", "large"}

// ThemeModes are the accepted Theme.Mode values; empty means "dark".
var ThemeModes = []string{"dark", "light"}

// ThemeTransitions are the accepted Theme.Transition values (step and screen changes);
// empty means "up". Keep in sync with TRANSITIONS in web/src/lib/theme.ts.
var ThemeTransitions = []string{"up", "side", "fade", "zoom", "none"}

const (
	maxWelcomeTitle   = 200
	maxWelcomeMessage = 5000
	maxWelcomeButton  = 60
)

var hexColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Theme customizes how the public form looks. The zero value is the default look.
type Theme struct {
	Mode            string `json:"mode,omitempty"`             // "dark" (default) or "light"
	PrimaryColor    string `json:"primary_color,omitempty"`    // "#RRGGBB"
	BackgroundColor string `json:"background_color,omitempty"` // "#RRGGBB"
	TextColor       string `json:"text_color,omitempty"`       // "#RRGGBB"; empty follows the mode
	Transition      string `json:"transition,omitempty"`       // one of ThemeTransitions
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
func ValidateTheme(t Theme) []string {
	var errs []string
	add := func(field, format string, args ...any) {
		errs = append(errs, "theme."+field+": "+fmt.Sprintf(format, args...))
	}
	for _, c := range []struct{ field, value string }{
		{"primary_color", t.PrimaryColor}, {"background_color", t.BackgroundColor},
		{"text_color", t.TextColor},
	} {
		if c.value != "" && !hexColorPattern.MatchString(c.value) {
			add(c.field, "must be a color like #RRGGBB")
		}
	}
	if t.Mode != "" && !contains(ThemeModes, t.Mode) {
		add("mode", "unknown mode %q", t.Mode)
	}
	if t.Transition != "" && !contains(ThemeTransitions, t.Transition) {
		add("transition", "unknown transition %q", t.Transition)
	}
	if t.Font != "" && !contains(ThemeFonts, t.Font) {
		add("font", "unknown font %q", t.Font)
	}
	if t.Radius != "" && !contains(ThemeRadii, t.Radius) {
		add("radius", "unknown radius %q", t.Radius)
	}
	for _, c := range []struct{ field, value string }{
		{"logo_url", t.LogoURL}, {"cover_url", t.CoverURL},
	} {
		if !validImageRef(c.value) {
			add(c.field, "must be a full http(s) link or an uploaded file")
		}
	}
	return errs
}

// ValidateWelcome returns problems as "welcome.<field>: <message>".
// A disabled welcome screen is not validated.
func ValidateWelcome(w Welcome) []string {
	if !w.Enabled {
		return nil
	}
	var errs []string
	add := func(field, format string, args ...any) {
		errs = append(errs, "welcome."+field+": "+fmt.Sprintf(format, args...))
	}
	if len([]rune(w.Title)) > maxWelcomeTitle {
		add("title", "must be at most %d characters", maxWelcomeTitle)
	}
	if len([]rune(w.Message)) > maxWelcomeMessage {
		add("message", "must be at most %d characters", maxWelcomeMessage)
	}
	if len([]rune(w.ButtonLabel)) > maxWelcomeButton {
		add("button_label", "must be at most %d characters", maxWelcomeButton)
	}
	if !validImageRef(w.ImageURL) {
		add("image_url", "must be a full http(s) link or an uploaded file")
	}
	return errs
}

// validImageRef accepts empty, an uploaded file path or an http(s) link.
func validImageRef(raw string) bool {
	if raw == "" || UploadPathPattern.MatchString(raw) {
		return true
	}
	_, ok := parseHTTPURL(raw)
	return ok
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}
