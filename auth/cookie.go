package auth

import (
	"net/http"
	"time"
)

// IsTLS returns true if the request arrived over TLS.
func IsTLS(r *http.Request) bool {
	return r.TLS != nil
}

// NewCookie returns an HTTP cookie with the requested
// id, value and duration/expiration.
// Secure is only set over TLS.
func NewCookie(value, id string, t time.Duration,
	secure bool) *http.Cookie {
	return &http.Cookie{ // #nosec G124
		Name:     id,
		Value:    value,
		Path:     "/",
		MaxAge:   int(t.Seconds()),
		Expires:  time.Now().Add(t),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
	}
}
