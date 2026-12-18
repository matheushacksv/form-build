package models

import (
	"strings"
	"testing"
)

func TestValidateEnding(t *testing.T) {
	cases := []struct {
		name   string
		ending Ending
		want   string // substring of the joined problems; "" means valid
	}{
		{"default", Ending{}, ""},
		{"custom message", Ending{Title: "Valeu!", Message: "Até logo", ImageURL: "https://x.com/a.png",
			VideoURL: "https://youtu.be/abc", ButtonLabel: "Site", ButtonURL: "https://x.com"}, ""},
		{"uploaded image", Ending{ImageURL: "/files/01a28016-1921-7d85-b6e6-b58739b47ddc"}, ""},
		{"other path", Ending{ImageURL: "/files/../etc"}, "ending.image_url"},
		{"vimeo", Ending{VideoURL: "https://vimeo.com/123"}, ""},
		{"panda video", Ending{VideoURL: "https://player-vz-1a2b3c4d-5e6.tv.pandavideo.com.br/embed/?v=0f1e2d3c-aaaa-bbbb-cccc-1234567890ab"}, ""},
		{"panda without id", Ending{VideoURL: "https://player-vz-1a2b3c4d-5e6.tv.pandavideo.com.br/embed/"}, "ending.video_url: must be a YouTube"},
		{"panda lookalike", Ending{VideoURL: "https://player-vz-1.tv.pandavideo.com.br.evil.com/embed/?v=abc"}, "ending.video_url: must be a YouTube"},
		{"video file", Ending{VideoURL: "https://cdn.x.com/v/intro.MP4"}, ""},
		{"video page", Ending{VideoURL: "https://x.com/watch"}, "ending.video_url: must be a YouTube"},
		{"javascript image", Ending{ImageURL: "javascript:alert(1)"}, "ending.image_url: must be a full http(s) link"},
		{"relative button", Ending{ButtonLabel: "Ir", ButtonURL: "/x"}, "ending.button_url"},
		{"label without link", Ending{ButtonLabel: "Ir"}, "ending.button: label and link go together"},
		{"redirect", Ending{Type: EndingRedirect, RedirectURL: "https://x.com/obrigado?a=1"}, ""},
		{"redirect missing", Ending{Type: EndingRedirect}, "ending.redirect_url: is required"},
		{"redirect data url", Ending{Type: EndingRedirect, RedirectURL: "data:text/html,x"}, "ending.redirect_url: must be"},
		{"redirect on message", Ending{RedirectURL: "https://x.com"}, "only allowed when type is redirect"},
		{"redirect placeholder query", Ending{Type: EndingRedirect, RedirectURL: "https://x.com/ok?e={email}&n={nome}#{x}"}, ""},
		{"redirect placeholder host", Ending{Type: EndingRedirect, RedirectURL: "https://{host}.com/a"}, "ending.redirect_url: placeholders are only allowed"},
		{"redirect placeholder scheme", Ending{Type: EndingRedirect, RedirectURL: "{u}://x.com"}, "ending.redirect_url: placeholders are only allowed"},
		{"redirect placeholder path", Ending{Type: EndingRedirect, RedirectURL: "https://x.com/{p}?a=1"}, "ending.redirect_url: placeholders are only allowed"},
		{"button placeholder", Ending{ButtonLabel: "Ir", ButtonURL: "https://x.com?e={email}"}, ""},
		{"button placeholder host", Ending{ButtonLabel: "Ir", ButtonURL: "https://x.com@{h}/"}, "ending.button_url: placeholders are only allowed"},
		{"unknown type", Ending{Type: "popup"}, `ending.type: unknown type "popup"`},
		{"long title", Ending{Title: strings.Repeat("a", 201)}, "ending.title"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := strings.Join(ValidateEnding(tc.ending), "\n")
			if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
				t.Fatalf("want %q, got %q", tc.want, got)
			}
		})
	}
}

func TestValidateEndingWhatsApp(t *testing.T) {
	cases := []struct {
		ending Ending
		want   string
	}{
		{Ending{WhatsappNumber: "+5511999998888"}, ""},
		{Ending{WhatsappNumber: "123", WhatsappMessage: strings.Repeat("a", 1001)}, "must be a phone number with country code"},
		{Ending{WhatsappLabel: "Chat"}, "ending.whatsapp_number: is required"},
		{Ending{Type: EndingRedirect, RedirectURL: "https://example.com", WhatsappLabel: strings.Repeat("a", 61)}, ""},
	}
	for _, tc := range cases {
		errs := strings.Join(ValidateEnding(tc.ending), "\n")
		if tc.want != "" && !strings.Contains(errs, tc.want) {
			t.Errorf("want %q, got %s", tc.want, errs)
		}
		if tc.want == "" && errs != "" {
			t.Errorf("valid ending: %s", errs)
		}
	}
}

func TestValidateEndingBooking(t *testing.T) {
	cases := []struct {
		ending  Ending
		scoring *Scoring
		want    string
	}{
		{Ending{Booking: &EndingBooking{Show: "bad"}}, nil, "ending.booking.show: must be empty, warm or hot"},
		{Ending{Booking: &EndingBooking{Show: "hot"}}, nil, "ending.booking.show: needs lead scoring"},
		{Ending{Booking: &EndingBooking{Show: "hot"}}, &Scoring{Warm: 20, Hot: 80}, ""},
		{Ending{Type: EndingRedirect, RedirectURL: "https://example.com", Booking: &EndingBooking{}}, nil, "ending.booking: only allowed when type is message"},
		{Ending{Booking: &EndingBooking{Title: strings.Repeat("é", 121)}}, nil, "ending.booking.title: must be at most 120 characters"},
	}
	for _, tc := range cases {
		got := strings.Join(ValidateEnding(tc.ending, tc.scoring), "\n")
		if tc.want == "" && got != "" || tc.want != "" && !strings.Contains(got, tc.want) {
			t.Errorf("want %q, got %q", tc.want, got)
		}
	}
}

func TestValidateFieldsDefaultCountry(t *testing.T) {
	ok := ValidateFields([]Field{{ID: "p", Type: FieldPhone, Label: "Tel", DefaultCountry: "PT"}})
	if len(ok) != 0 {
		t.Fatalf("unexpected %v", ok)
	}
	bad := strings.Join(ValidateFields([]Field{
		{ID: "p", Type: FieldPhone, Label: "Tel", DefaultCountry: "bra"},
		{ID: "t", Type: FieldShortText, Label: "T", DefaultCountry: "BR"},
	}), "\n")
	for _, want := range []string{"fields[0].default_country: must be a 2-letter", "fields[1].default_country: only allowed for phone"} {
		if !strings.Contains(bad, want) {
			t.Fatalf("want %q in %q", want, bad)
		}
	}
}

func TestValidateOptionPoints(t *testing.T) {
	fields := []Field{{ID: "pick", Type: FieldSingleChoice, Label: "Pick", Options: []Option{{Value: "a", Label: "A", Points: -1001}, {Value: "b", Label: "B", Points: 1001}}}}
	got := ValidateFields(fields)
	want := []string{"fields[0].options[0].points: must be between -1000 and 1000", "fields[0].options[1].points: must be between -1000 and 1000"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %v, want %v", got, want)
	}
}
