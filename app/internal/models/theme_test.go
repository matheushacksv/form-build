package models

import (
	"strings"
	"testing"
)

func TestValidateTheme(t *testing.T) {
	const up = "/files/01a28016-1921-7d85-b6e6-b58739b47ddc"
	cases := []struct {
		name  string
		theme Theme
		want  string // substring of the joined problems; "" means valid
	}{
		{"default", Theme{}, ""},
		{"full", Theme{PrimaryColor: "#112233", BackgroundColor: "#AABBCC", Font: "lora", Radius: "large",
			LogoURL: up, CoverURL: "https://x.com/c.png"}, ""},
		{"light mode", Theme{Mode: "light"}, ""},
		{"unknown mode", Theme{Mode: "sepia"}, "theme.mode"},
		{"text color and transition", Theme{TextColor: "#EEEEEE", Transition: "side"}, ""},
		{"bad text color", Theme{TextColor: "white"}, "theme.text_color"},
		{"unknown transition", Theme{Transition: "spin"}, "theme.transition"},
		{"short hex", Theme{PrimaryColor: "#123"}, "theme.primary_color"},
		{"named color", Theme{BackgroundColor: "red"}, "theme.background_color"},
		{"css injection", Theme{PrimaryColor: "#112233;background:url(x)"}, "theme.primary_color"},
		{"unknown font", Theme{Font: "Comic Sans"}, "theme.font"},
		{"unknown radius", Theme{Radius: "huge"}, "theme.radius"},
		{"bad logo", Theme{LogoURL: "javascript:alert(1)"}, "theme.logo_url"},
		{"other path", Theme{CoverURL: "/files/../etc"}, "theme.cover_url"},
	}
	for _, c := range cases {
		got := strings.Join(ValidateTheme(c.theme), "|")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestValidateWelcome(t *testing.T) {
	cases := []struct {
		name string
		w    Welcome
		want string
	}{
		{"disabled ignores content", Welcome{Title: strings.Repeat("a", 999), ImageURL: "x"}, ""},
		{"enabled empty", Welcome{Enabled: true}, ""},
		{"enabled full", Welcome{Enabled: true, Title: "Oi", Message: "ç", ImageURL: "https://x.com/a.png", ButtonLabel: "Vamos"}, ""},
		{"long title", Welcome{Enabled: true, Title: strings.Repeat("a", 201)}, "welcome.title"},
		{"runes not bytes", Welcome{Enabled: true, ButtonLabel: strings.Repeat("ç", 60)}, ""},
		{"long button", Welcome{Enabled: true, ButtonLabel: strings.Repeat("ç", 61)}, "welcome.button_label"},
		{"long message", Welcome{Enabled: true, Message: strings.Repeat("a", 5001)}, "welcome.message"},
		{"bad image", Welcome{Enabled: true, ImageURL: "ftp://x"}, "welcome.image_url"},
	}
	for _, c := range cases {
		got := strings.Join(ValidateWelcome(c.w), "|")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
