package models

import "strings"

// MetaKeys are the traffic-source keys stored with a response, in display order.
var MetaKeys = []string{
	"utm_source", "utm_medium", "utm_campaign", "utm_term", "utm_content", "utm_id",
	"fbclid", "gclid", "ttclid", "referrer",
}

const maxMetaValueRunes = 500

// SanitizeMeta keeps only whitelisted keys with string values: trimmed, non-empty,
// truncated to 500 runes. Anything else is dropped silently. Never returns nil.
func SanitizeMeta(raw any) map[string]string {
	out := map[string]string{}
	m, ok := raw.(map[string]any)
	if !ok {
		return out
	}
	for _, k := range MetaKeys {
		s, ok := m[k].(string)
		if !ok {
			continue
		}
		s = strings.TrimSpace(s)
		if r := []rune(s); len(r) > maxMetaValueRunes {
			s = string(r[:maxMetaValueRunes])
		}
		if s != "" {
			out[k] = s
		}
	}
	return out
}
