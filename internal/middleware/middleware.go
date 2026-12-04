package middleware

import (
	"context"
	"crypto/subtle"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/tubbabutta/MediMinder/internal/auth"
	"github.com/tubbabutta/MediMinder/internal/csrf"
	"github.com/tubbabutta/MediMinder/internal/db"
	"github.com/tubbabutta/MediMinder/internal/models"
)

type ctxKey string

const UserKey ctxKey = "user"

func UserFrom(ctx context.Context) *models.User {
	u, _ := ctx.Value(UserKey).(*models.User)
	return u
}

func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self'; img-src 'self' data:; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func RequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Truncate(time.Millisecond))
	})
}

type SessionAuth struct {
	Store          *db.Store
	Secure         bool
	Site           http.SameSite
	InstallToken   string
	BootstrapEmail string
}

func (s SessionAuth) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := ""
		if c, err := r.Cookie(auth.SessionCookieName); err == nil {
			raw = c.Value
		}
		if raw == "" {
			if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
				raw = strings.TrimPrefix(h, "Bearer ")
			}
		}
		if raw != "" {
			// Install-bound Android builds may present INSTALL_API_TOKEN as Bearer.
			if s.InstallToken != "" &&
				subtle.ConstantTimeCompare([]byte(raw), []byte(s.InstallToken)) == 1 &&
				s.BootstrapEmail != "" {
				if u, err := s.Store.UserByEmail(r.Context(), s.BootstrapEmail); err == nil {
					ctx := context.WithValue(r.Context(), UserKey, u)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
			}
			u, err := s.Store.UserBySessionTokenHash(r.Context(), auth.HashToken(raw))
			if err == nil {
				ctx := context.WithValue(r.Context(), UserKey, u)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// RequireInstallToken gates /api/* when token is non-empty. Web UI and other
// Magrathea hosts/services are unaffected. Empty token disables the gate.
func RequireInstallToken(token string) func(http.Handler) http.Handler {
	expected := strings.TrimSpace(token)
	return func(next http.Handler) http.Handler {
		if expected == "" {
			return next
		}
		want := []byte(expected)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasPrefix(r.URL.Path, "/api/") {
				next.ServeHTTP(w, r)
				return
			}
			got := strings.TrimSpace(r.Header.Get("X-MediMinder-Install-Token"))
			if subtle.ConstantTimeCompare([]byte(got), want) != 1 {
				http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if UserFrom(r.Context()) == nil {
			if wantsJSON(r) {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func CSRF(p *csrf.Protector) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
				if strings.HasPrefix(r.URL.Path, "/api/") {
					// API uses Bearer session token for Android; CSRF applies to cookie form posts.
					if authHeader := r.Header.Get("Authorization"); strings.HasPrefix(authHeader, "Bearer ") {
						next.ServeHTTP(w, r)
						return
					}
				}
				if err := r.ParseForm(); err != nil {
					http.Error(w, "bad form", http.StatusBadRequest)
					return
				}
				if !p.Validate(r) {
					http.Error(w, "invalid CSRF token", http.StatusForbidden)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func wantsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json") ||
		strings.HasPrefix(r.URL.Path, "/api/")
}
