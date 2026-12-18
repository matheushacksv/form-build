package booking

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"strings"
	"time"
)

// TokenTTL is how long a response may keep booking after submitting.
const TokenTTL = 24 * time.Hour

// Signer issues the token that opens the calendar of one response. A bare response id in
// its place would let anyone book in the name of any response.
type Signer struct{ key []byte }

// NewSigner derives its own key from the app secret, so a booking token is useless
// anywhere else the secret is used.
func NewSigner(secret string) *Signer {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("booking-token-v1"))
	return &Signer{key: mac.Sum(nil)}
}

func (s *Signer) sign(payload string) []byte {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(payload))
	return mac.Sum(nil)
}

// Issue returns the token of a response, valid for TokenTTL.
func (s *Signer) Issue(responseID string, now time.Time) string {
	payload := responseID + "|" + strconv.FormatInt(now.Add(TokenTTL).Unix(), 10)
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(payload)) + "." + enc(s.sign(payload))
}

// Verify returns the response id of a genuine, unexpired token.
func (s *Signer) Verify(token string, now time.Time) (string, bool) {
	body, sig, ok := strings.Cut(token, ".")
	if !ok {
		return "", false
	}
	payload, err1 := base64.RawURLEncoding.DecodeString(body)
	got, err2 := base64.RawURLEncoding.DecodeString(sig)
	if err1 != nil || err2 != nil || !hmac.Equal(got, s.sign(string(payload))) {
		return "", false
	}
	id, exp, ok := strings.Cut(string(payload), "|")
	unix, err := strconv.ParseInt(exp, 10, 64)
	if !ok || err != nil || !now.Before(time.Unix(unix, 0)) {
		return "", false
	}
	return id, true
}
