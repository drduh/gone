package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const (
	cookieID    = "test-cookie"
	cookieMode  = http.SameSiteStrictMode
	cookieTime  = time.Hour
	cookieValue = "cookie-value"
)

// TestCookieHTTP tests cookie attributes over plain HTTP.
func TestCookieHTTP(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, "/", nil)

	cookie := NewCookie(cookieValue, cookieID, cookieTime, IsTLS(req))
	if cookie.Value != cookieValue {
		t.Errorf("Expected %q, got %q", cookieValue, cookie.Value)
	}
	if !cookie.HttpOnly {
		t.Errorf("Expected HttpOnly=true, got false")
	}
	if cookie.SameSite != cookieMode {
		t.Errorf("Expected SameSite=%d, got %d", cookieMode, cookie.SameSite)
	}
	if cookie.Secure {
		t.Errorf("Expected Secure=false over HTTP, got true")
	}
}

// TestCookieSecureTLS tests Secure is set over TLS.
func TestCookieSecureTLS(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, "https://localhost/", nil)

	if !NewCookie(cookieValue, cookieID, cookieTime, IsTLS(req)).Secure {
		t.Errorf("Expected Secure=true over TLS")
	}
}

// TestNewCookie tests NewCookie correctly sets a cookie.
func TestNewCookie(t *testing.T) {
	cookie := NewCookie(cookieValue, cookieID, cookieTime, true)
	if cookie.Path != "/" {
		t.Errorf("Expected Path=%q, got %q", "/",
			cookie.Path)
	}
	if cookie.Name != cookieID {
		t.Errorf("Expected ID=%q, got %q",
			cookieID, cookie.Name)
	}
	if cookie.Value != cookieValue {
		t.Errorf("Expected Value=%q, got %q",
			cookieValue, cookie.Value)
	}
	if !cookie.HttpOnly {
		t.Errorf("Expected HttpOnly=true, got false")
	}
	if cookie.SameSite != cookieMode {
		t.Errorf("Expected SameSite=%d, got %d",
			cookieMode, cookie.SameSite)
	}
	if !cookie.Secure {
		t.Errorf("Expected Secure=true, got false")
	}
	if cookie.Expires.Before(
		time.Now().Add(cookieTime - time.Second)) {
		t.Errorf("Cookie expiration is invalid")
	}
}
