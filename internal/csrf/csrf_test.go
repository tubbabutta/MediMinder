package csrf

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFreshTokenValid(t *testing.T) {
	p := New("test-secret", false)
	token := p.Issue(httptest.NewRecorder())
	if !p.validToken(token) {
		t.Fatal("fresh token should be valid")
	}
}

func TestStaleTokenRejected(t *testing.T) {
	p := New("test-secret", false)
	stale := signedToken(p.Secret, time.Now().UTC().Add(-13*time.Hour).Unix())
	if p.validToken(stale) {
		t.Fatal("token older than MaxAge must be rejected")
	}
}

func TestTamperedTokenRejected(t *testing.T) {
	p := New("test-secret", false)
	token := p.Issue(httptest.NewRecorder())
	bad := token[:len(token)-1] + "x"
	if p.validToken(bad) {
		t.Fatal("tampered token must be rejected")
	}
}

func signedToken(secret []byte, ts int64) string {
	nonce := base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef"))
	payload := nonce + "." + itoa(ts)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return payload + "." + sig
}
