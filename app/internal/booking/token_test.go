package booking

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

func TestTokenRoundTripForgeryAndExpiry(t *testing.T) {
	s := NewSigner("0123456789abcdef0123456789abcdef")
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	id := "0197f3a0-0000-7000-8000-000000000001"
	token := s.Issue(id, now)

	if got, ok := s.Verify(token, now.Add(time.Hour)); !ok || got != id {
		t.Fatalf("valid token: %q %v", got, ok)
	}
	if _, ok := s.Verify(token, now.Add(TokenTTL)); ok {
		t.Fatal("expired token accepted")
	}
	if _, ok := NewSigner("another-secret-another-secret-0000").Verify(token, now); ok {
		t.Fatal("token of another secret accepted")
	}
	// Swap the response id but keep the signature.
	_, sig, _ := strings.Cut(token, ".")
	forged := base64.RawURLEncoding.EncodeToString([]byte("0197f3a0-0000-7000-8000-000000000002|"+"9999999999")) + "." + sig
	for _, bad := range []string{forged, "", ".", "abc", token + "x", id} {
		if _, ok := s.Verify(bad, now); ok {
			t.Fatalf("%q accepted", bad)
		}
	}
}
