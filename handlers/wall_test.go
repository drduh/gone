package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/drduh/gone/auth"
)

// TestWallGet tests reading wall content.
func TestWallGet(t *testing.T) {
	app := newTestApp()
	app.Require.Wall = false
	app.WallContent = testContentWall

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, app.WallModify, nil)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusOK)

	var got string
	if err := json.NewDecoder(
		rr.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if got != testContentWall {
		t.Errorf("expected wall content %q, got %q",
			testContentWall, got)
	}
}

// TestWallPostUpdate tests updating wall content.
func TestWallPostUpdate(t *testing.T) {
	app := newTestApp()
	app.Require.Wall = false
	values := "wall=new content"

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.WallModify,
		strings.NewReader(values))
	req.Header.Set("Content-Type", formContentType)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusOK)

	var got string
	if err := json.NewDecoder(
		rr.Body).Decode(&got); err != nil {
		t.Errorf("failed to decode wall response: %v", err)
	}
	if got != "new content" {
		t.Errorf("expected wall content %q, got %q",
			"new content", got)
	}
}

// TestWallPostClear tests clearing wall content.
func TestWallPostClear(t *testing.T) {
	app := newTestApp()
	app.Require.Wall = false
	app.WallContent = testContentWall

	values := formFieldClear + "=1"
	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.WallModify,
		strings.NewReader(values))
	req.Header.Set("Content-Type", formContentType)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusOK)

	var got string
	if err := json.NewDecoder(
		rr.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode wall response: %v", err)
	}
	if got != "" {
		t.Errorf("expected wall content cleared, got %q", got)
	}

	assertWallClear(t, app)
}

// TestWallPostDownload tests downloading wall content.
func TestWallPostDownload(t *testing.T) {
	app := newTestApp()
	app.Require.Wall = false
	app.WallContent = testContentWall

	form := url.Values{}
	form.Set(formFieldDownload, formFieldWall)

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.WallModify,
		strings.NewReader(form.Encode()),
	)
	req.Header.Set("Content-Type", formContentType)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusOK)

	got := rr.Header().Get("Content-Disposition")
	want := `attachment; filename="wall.txt"`
	if got != want {
		t.Fatalf("invalid Content-Disposition: got %q, want %q",
			got, want)
	}

	if got := rr.Body.String(); got != testContentWall {
		t.Fatalf("expected wall content %q, got %q",
			testContentWall, got)
	}
}

// TestWallDeny tests denied Wall requests.
func TestWallDeny(t *testing.T) {
	app := newTestApp()
	app.Require.Wall = true
	app.WallContent = testContentWall

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.WallModify,
		strings.NewReader("wall=new content"))
	req.Header.Set("Content-Type", formContentType)
	rr := serveDeniedRequest(t, app, req)
	assertDenied(t, rr, app.Deny)

	if app.WallContent != testContentWall {
		t.Fatalf("expected wall content unchanged, got %q",
			app.WallContent)
	}
}

// TestWallPostTooLong tests content over the limit.
func TestWallPostTooLong(t *testing.T) {
	app := newTestAppWithStorage()
	app.Require.Wall = false
	app.WallLimits.LengthChars = 4

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.WallModify,
		strings.NewReader("wall=hello"))
	req.Header.Set("Content-Type", formContentType)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusBadRequest)

	if app.WallContent != testContentWall {
		t.Fatal("expected wall unchanged")
	}
}

// TestWallPostBrowser tests browser updates redirect.
func TestWallPostBrowser(t *testing.T) {
	app := newTestApp()
	app.Require.Wall = false

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.WallModify,
		strings.NewReader("wall=hi"))
	req.Header.Set("Content-Type", formContentType)
	req.Header.Set("Accept", "text/html")
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusSeeOther)

	if app.WallContent != "hi" {
		t.Fatalf("wall = %q; want hi", app.WallContent)
	}
}

// FuzzWall checks a post within limits is stored as sent.
func FuzzWall(f *testing.F) {
	app := newTestApp()
	app.Require.Wall = false
	mux := newTestMux(app)

	limit := app.WallLimits.LengthChars
	for _, s := range []string{
		"", "new content", testContentWall, "&wall=x", "%41+",
		strings.Repeat("a", limit), strings.Repeat("a", limit+1),
		strings.Repeat("é", limit), strings.Repeat("é", limit+1),
		strings.Repeat("\xff", limit),
		"\x00", "\xff\xfe", "a\r\r\nb", "\v\f", "\u00a0", "\u0085",
		"ſ", "\u212a", "İ", "a==b", "=", ";;;", `"""`, "(((",
	} {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, content string) {
		app.ClearStorage()
		app.RequestThrottle = auth.RequestThrottle{}

		body := url.Values{formFieldWall: {content}}.Encode()
		content = strings.ReplaceAll(content, "\r\n", "\n")
		req := httptest.NewRequestWithContext(t.Context(),
			http.MethodPost, app.WallModify,
			strings.NewReader(body))
		req.Header.Set("Content-Type", formContentType)
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		chars := utf8.RuneCountInString(content)
		accepted := rr.Code == http.StatusOK
		if accepted != (chars <= limit) {
			t.Fatalf("%d characters (limit %d): status %d",
				chars, limit, rr.Code)
		}

		want := ""
		if accepted {
			want = content
		}
		got, meta := app.GetWall()
		if got != want {
			t.Fatalf("%q: status %d, stored %q",
				content, rr.Code, got)
		}

		if accepted && (meta.WallChars != chars || meta.WallCap > 100) {
			t.Fatalf("%q: %d characters shown as %d (%d%%)",
				content, chars, meta.WallChars, meta.WallCap)
		}
	})
}

// TestWallLineBreaks tests a line break counts as one character.
func TestWallLineBreaks(t *testing.T) {
	app := newTestApp()
	app.Require.Wall = false
	app.WallLimits.LengthChars = 7

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.WallModify,
		strings.NewReader(url.Values{
			formFieldWall: {"a\r\nb\r\n\r\nc"}}.Encode()))
	req.Header.Set("Content-Type", formContentType)
	assertStatus(t, serveRequest(t, app, req), http.StatusOK)

	if app.WallContent != "a\nb\n\nc" || app.WallChars != 6 {
		t.Errorf("wall = %q, %d chars", app.WallContent, app.WallChars)
	}
}
