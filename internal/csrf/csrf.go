package csrf

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strings"
	"time"
)

const (
	CookieName = "mm_csrf"
	FormField  = "csrf_token"
	HeaderName = "X-CSRF-Token"
	// MaxAge is how long a CSRF token remains valid after issuance.
	MaxAge = 12 * time.Hour
)

type Protector struct {
	Secret []byte
	Secure bool
}

func New(secret string, secure bool) *Protector {
	return &Protector{Secret: []byte(secret), Secure: secure}
}

func (p *Protector) Issue(w http.ResponseWriter) string {
	nonce := make([]byte, 16)
	_, _ = rand.Read(nonce)
	ts := time.Now().UTC().Unix()
	payload := base64.RawURLEncoding.EncodeToString(nonce) + "." + itoa(ts)
	mac := hmac.New(sha256.New, p.Secret)
	mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	token := payload + "." + sig

	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: false, // readable by same-origin JS if needed; forms use hidden field
		Secure:   p.Secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(MaxAge.Seconds()),
	})
	return token
}

func (p *Protector) Validate(r *http.Request) bool {
	submitted := r.Header.Get(HeaderName)
	if submitted == "" {
		submitted = r.FormValue(FormField)
	}
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" || submitted == "" {
		return false
	}
	if subtleConstantTimeEq(c.Value, submitted) && p.validToken(submitted) {
		return true
	}
	return false
}

func (p *Protector) validToken(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}
	payload := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, p.Secret)
	mac.Write([]byte(payload))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !subtleConstantTimeEq(expected, parts[2]) {
		return false
	}
	ts, ok := parseUnix(parts[1])
	if !ok {
		return false
	}
	age := time.Now().UTC().Unix() - ts
	if age < 0 {
		age = -age
		// Allow a small clock skew window.
		if age > 60 {
			return false
		}
		return true
	}
	return age <= int64(MaxAge.Seconds())
}

func parseUnix(s string) (int64, bool) {
	if s == "" {
		return 0, false
	}
	var n int64
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	return n, true
}

func subtleConstantTimeEq(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var v byte
	for i := 0; i < len(a); i++ {
		v |= a[i] ^ b[i]
	}
	return v == 0
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
