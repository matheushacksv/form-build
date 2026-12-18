package models

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
)

type EndingType string

const (
	// EndingMessage shows the platform's confirmation screen, optionally customized.
	// It is also what an empty Type means.
	EndingMessage EndingType = "message"
	// EndingRedirect sends the respondent to RedirectURL after submitting.
	EndingRedirect EndingType = "redirect"
)

const (
	maxEndingTitle   = 200
	maxEndingMessage = 5000
	maxEndingLabel   = 60
	maxURLLength     = 2000
)

// Ending configures what respondents see after submitting. The zero value is the
// default confirmation screen. It is part of the working copy and is frozen into
// each published version like the fields.
type Ending struct {
	Type    EndingType `json:"type,omitempty"`
	Title   string     `json:"title,omitempty"`
	Message string     `json:"message,omitempty"` // plain text, line breaks kept
	// ImageURL is shown above the message: an http(s) link or an uploaded file
	// path ("/files/<id>", see UploadPathPattern).
	ImageURL string `json:"image_url,omitempty"`
	// VideoURL is a YouTube, Vimeo or Panda Video link, or a direct .mp4/.webm/.ogg file.
	VideoURL string `json:"video_url,omitempty"`
	// Optional call-to-action button; label and URL go together.
	ButtonLabel string `json:"button_label,omitempty"`
	ButtonURL   string `json:"button_url,omitempty"`
	// WhatsApp button: E.164 number, opening message ({field_id} allowed) and button
	// text ("" means the default).
	WhatsappNumber  string `json:"whatsapp_number,omitempty"`
	WhatsappMessage string `json:"whatsapp_message,omitempty"`
	WhatsappLabel   string `json:"whatsapp_label,omitempty"`
	// Effect plays when the screen opens; Confetti is the older form of effect "confetti".
	Effect   *Effect `json:"effect,omitempty"`
	Confetti bool    `json:"confetti,omitempty"`
	// Booking shows the calendar on this screen (message endings only).
	Booking *EndingBooking `json:"booking,omitempty"`
	// HideSubmitAnother removes the "submit another response" link.
	HideSubmitAnother bool `json:"hide_submit_another,omitempty"`

	RedirectURL string `json:"redirect_url,omitempty"`
}

var (
	youTubeHosts = []string{"youtube.com", "www.youtube.com", "m.youtube.com", "youtu.be", "www.youtube-nocookie.com"}
	vimeoHosts   = []string{"vimeo.com", "www.vimeo.com", "player.vimeo.com"}
	// Panda Video serves each account from its own player subdomain.
	pandaHost      = regexp.MustCompile(`^player-vz-[a-z0-9-]+\.tv\.pandavideo\.com(\.br)?$`)
	pandaVideoID   = regexp.MustCompile(`^[\w-]+$`)
	videoFileExt   = regexp.MustCompile(`(?i)\.(mp4|webm|ogg)$`)
	errNotHTTPLink = "must be a full http(s) link"

	// placeholderPattern matches a {field_id} answer placeholder.
	placeholderPattern = regexp.MustCompile(`\{[a-z][a-z0-9_]{0,63}\}`)

	// UploadPathPattern matches files served by the API (GET /files/:id).
	UploadPathPattern = regexp.MustCompile(`^/files/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

// ValidateEnding returns problems as "ending.<field>: <message>".
func ValidateEnding(e Ending, scoring ...*Scoring) []string {
	var errs []string
	scoringOn := len(scoring) > 0 && scoring[0] != nil
	add := func(field, format string, args ...any) {
		errs = append(errs, "ending."+field+": "+fmt.Sprintf(format, args...))
	}
	checkURL := func(field, raw string) *url.URL {
		if raw == "" {
			return nil
		}
		u, ok := parseHTTPURL(raw)
		if !ok {
			add(field, "%s", errNotHTTPLink)
		}
		return u
	}
	// checkTemplateURL is checkURL for links that may hold {field_id} placeholders.
	checkTemplateURL := func(field, raw string) {
		if raw == "" {
			return
		}
		if placeholderBeforeQuery(raw) {
			add(field, "placeholders are only allowed in the query string or fragment")
			return
		}
		checkURL(field, placeholderPattern.ReplaceAllString(raw, "x"))
	}
	if e.Booking != nil {
		switch e.Booking.Show {
		case "", "warm", "hot":
		default:
			add("booking.show", "must be empty, warm or hot")
		}
		if (e.Booking.Show == "warm" || e.Booking.Show == "hot") && !scoringOn {
			add("booking.show", "needs lead scoring")
		}
		if len([]rune(e.Booking.Title)) > 120 {
			add("booking.title", "must be at most 120 characters")
		}
		if e.Type == EndingRedirect {
			add("booking", "only allowed when type is message")
		}
	}

	switch e.Type {
	case "", EndingMessage:
		validateEffect(e.Effect, "ending.effect", func(path, format string, args ...any) { add(strings.TrimPrefix(path, "ending."), format, args...) })
		if len([]rune(e.Title)) > maxEndingTitle {
			add("title", "must be at most %d characters", maxEndingTitle)
		}
		if len([]rune(e.Message)) > maxEndingMessage {
			add("message", "must be at most %d characters", maxEndingMessage)
		}
		for _, problem := range validateImageURL(e.ImageURL) {
			add("image_url", "%s", problem)
		}
		for _, problem := range validateVideoURL(e.VideoURL) {
			add("video_url", "%s", problem)
		}
		checkTemplateURL("button_url", e.ButtonURL)
		if len([]rune(e.ButtonLabel)) > maxEndingLabel {
			add("button_label", "must be at most %d characters", maxEndingLabel)
		}
		if (strings.TrimSpace(e.ButtonLabel) == "") != (e.ButtonURL == "") {
			add("button", "label and link go together")
		}
		validateWhatsApp(e, add)
		if e.RedirectURL != "" {
			add("redirect_url", "only allowed when type is redirect")
		}
	case EndingRedirect:
		if e.RedirectURL == "" {
			add("redirect_url", "is required")
		} else {
			checkTemplateURL("redirect_url", e.RedirectURL)
		}
	default:
		add("type", "unknown type %q", e.Type)
	}
	return errs
}

func validateImageURL(raw string) []string {
	if raw == "" || UploadPathPattern.MatchString(raw) {
		return nil
	}
	if _, ok := parseHTTPURL(raw); !ok {
		return []string{errNotHTTPLink}
	}
	return nil
}

func validateVideoURL(raw string) []string {
	if raw == "" {
		return nil
	}
	u, ok := parseHTTPURL(raw)
	if !ok {
		return []string{errNotHTTPLink}
	}
	if !isSupportedVideo(u) {
		return []string{"must be a YouTube, Vimeo or Panda Video link, or a .mp4/.webm/.ogg file"}
	}
	return nil
}

func validateWhatsApp(e Ending, add func(string, string, ...any)) {
	if e.WhatsappNumber == "" {
		if e.WhatsappMessage != "" || e.WhatsappLabel != "" {
			add("whatsapp_number", "is required")
		}
		return
	}
	if !phonePattern.MatchString(e.WhatsappNumber) {
		add("whatsapp_number", "must be a phone number with country code")
	}
	if len([]rune(e.WhatsappMessage)) > 1000 {
		add("whatsapp_message", "must be at most 1000 characters")
	}
	if len([]rune(e.WhatsappLabel)) > 60 {
		add("whatsapp_label", "must be at most 60 characters")
	}
}

// placeholderBeforeQuery reports whether a placeholder sits in the scheme, host
// or path (before the first "?" or "#"). Answers are respondent-controlled, so
// they may only fill query values, never decide where the link points.
func placeholderBeforeQuery(raw string) bool {
	end := strings.IndexAny(raw, "?#")
	if end < 0 {
		end = len(raw)
	}
	return placeholderPattern.MatchString(raw[:end])
}

// parseHTTPURL accepts only absolute http(s) URLs with a host, so stored links can
// never run script (javascript:, data:) when rendered or followed.
func parseHTTPURL(raw string) (*url.URL, bool) {
	if len(raw) > maxURLLength || strings.TrimSpace(raw) != raw {
		return nil, false
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, false
	}
	return u, true
}

func isSupportedVideo(u *url.URL) bool {
	host := strings.ToLower(u.Hostname())
	for _, h := range append(youTubeHosts, vimeoHosts...) {
		if host == h {
			return true
		}
	}
	if pandaHost.MatchString(host) {
		return strings.Trim(u.Path, "/") == "embed" && pandaVideoID.MatchString(u.Query().Get("v"))
	}
	return videoFileExt.MatchString(path.Clean(u.Path))
}
