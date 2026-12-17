package models

import (
	"regexp"
	"strings"
)

// Limits per tracking key, in runes. Values are sent as is to the Meta Conversions API.
var trackingKeys = map[string]int{
	"event_id":         100,
	"fbp":              200,
	"fbc":              500,
	"event_source_url": 2000,
}

var eventIDPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]+$`)

// SanitizeTracking keeps the browser's Meta matching data (event_id shared with the
// Pixel for deduplication, _fbp/_fbc cookies, page URL) and adds the request's IP and
// user agent. Returns nil when the browser sent nothing: no Pixel on the form, so the
// IP is not stored.
func SanitizeTracking(raw any, clientIP, userAgent string) map[string]string {
	m, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	out := map[string]string{}
	for k, max := range trackingKeys {
		s, ok := m[k].(string)
		if !ok {
			continue
		}
		s = strings.TrimSpace(s)
		if r := []rune(s); len(r) > max {
			continue // truncated ids or cookies would never match; drop them
		}
		if s == "" || (k == "event_id" && !eventIDPattern.MatchString(s)) {
			continue
		}
		if k == "event_source_url" && !strings.HasPrefix(s, "https://") && !strings.HasPrefix(s, "http://") {
			continue
		}
		out[k] = s
	}
	if len(out) == 0 {
		return nil
	}
	if clientIP != "" {
		out["client_ip"] = clientIP
	}
	if ua := []rune(strings.TrimSpace(userAgent)); len(ua) > 0 {
		if len(ua) > 1000 {
			ua = ua[:1000]
		}
		out["client_user_agent"] = string(ua)
	}
	return out
}
