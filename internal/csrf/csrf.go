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
		MaxAge:   int((12 * time.Hour).Seconds()),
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
	return subtleConstantTimeEq(expected, parts[2])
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
