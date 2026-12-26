package handlers

import (
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/drduh/gone/auth"
)

// TestGetDefaultTheme tests fixed and time-based themes.
func TestGetDefaultTheme(t *testing.T) {
	if got := getDefaultTheme("lime"); got != "lime" {
		t.Fatalf("fixed theme = %q", got)
	}

	if got := getDefaultTheme(autoTheme); got != "light" &&
		got != "dark" {
		t.Fatalf("auto theme = %q", got)
	}
}

// TestGetTheme tests form selection, fallback, and cookie.
func TestGetTheme(t *testing.T) {
	themes := []string{"light", "dark", "lime"}

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, "/?theme=lime", nil)
	rr := httptest.NewRecorder()
	if got := getTheme(rr, req, "light", "id", time.Hour,
		themes); got != "lime" {
		t.Fatalf("selected theme = %q", got)
	}

	cookies := rr.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value != "lime" {
		t.Fatalf("cookie = %v", cookies)
	}

	req = httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, "/?theme=nope", nil)
	rr = httptest.NewRecorder()
	if got := getTheme(rr, req, "lime", "id", time.Hour,
		themes); got != "light" && got != "dark" {
		t.Fatalf("invalid theme fell back to %q", got)
	}

	req = httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "id", Value: "dark"})
	if got := getTheme(httptest.NewRecorder(), req, "light",
		"id", time.Hour, themes); got != "dark" {
		t.Fatalf("cookie theme = %q", got)
	}
}

// TestThemeSaved tests a theme is saved only when picked.
func TestThemeSaved(t *testing.T) {
	for path, want := range map[string]int{"/": 0, "/?theme=dark": 1} {
		rr := httptest.NewRecorder()
		getTheme(rr, httptest.NewRequestWithContext(t.Context(),
			http.MethodGet, path, nil),
			"lime", "id", time.Hour, []string{"dark"})

		if got := rr.Result().Cookies(); len(got) != want {
			t.Errorf("%s saved %v; want %d", path, got, want)
		}
	}
}

// TestIndexOptions tests index rendering with CSP and
// theme picking disabled, and with a theme selected.
func TestIndexOptions(t *testing.T) {
	app := newTestAppWithStorage()
	app.Require.Root = false
	app.Require.List = false
	app.CSP = true

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, "/?theme=dark", nil)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusOK)
	if rr.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("expected CSP header")
	}
	if !strings.Contains(rr.Body.String(), "file1") {
		t.Fatal("expected file list in index")
	}

	app.CSP = false
	app.Style.AllowPick = false
	app.Style.Theme = "lime"
	rr = serveRequest(t, app, httptest.NewRequestWithContext(
		t.Context(), http.MethodGet, "/", nil))
	assertStatus(t, rr, http.StatusOK)
	if rr.Header().Get("Content-Security-Policy") != "" {
		t.Fatal("expected no CSP header")
	}
	if len(rr.Result().Cookies()) != 0 {
		t.Fatal("expected no cookie with picking disabled")
	}
}

// TestThemeRules tests each default theme has one stylesheet rule.
func TestThemeRules(t *testing.T) {
	css, err := os.ReadFile("../assets/style.css")
	if err != nil {
		t.Fatal(err)
	}

	themes := newTestApp().Style.Available
	if len(themes) == 0 {
		t.Fatal("expected default themes")
	}

	for _, name := range themes {
		rule := `[data-theme="` + name + `"]`
		if got := strings.Count(string(css), rule); got != 1 {
			t.Errorf("%s rules = %d; want 1", rule, got)
		}
	}
}

// TestIndexTheme tests the index names and marks the current theme.
func TestIndexTheme(t *testing.T) {
	app := newTestApp()
	app.Require.Root = false
	app.Style.AllowPick = true

	rr := serveRequest(t, app, httptest.NewRequestWithContext(
		t.Context(), http.MethodGet, "/?theme=lime", nil))
	assertStatus(t, rr, http.StatusOK)

	body := rr.Body.String()
	if !strings.Contains(body,
		`<html lang="en" data-theme="lime">`) {
		t.Error("expected data-theme on html")
	}
	if strings.Contains(body, "<style") {
		t.Error("expected no style element")
	}
	if got := strings.Count(body, `aria-current="true"`); got != 1 {
		t.Errorf("current swatches = %d; want 1", got)
	}
	if !strings.Contains(body,
		`aria-label="lime" aria-current="true"`) {
		t.Error("expected the lime swatch marked current")
	}
}

// FuzzTheme checks the theme the index shows and saves.
func FuzzTheme(f *testing.F) {
	app := newTestApp()
	app.Require.Root = false
	app.Style.AllowPick = true
	mux := newTestMux(app)

	themes := app.Style.Available
	id := app.Cookie.ID
	for _, s := range []string{
		"", "light", "dark", "lime", "neon", "auto", "Dark", "dark ",
		" dark", "solarized", "😀", "<script>", strings.Repeat("x", 500),
		"0", "-5", "2.5", "999", "   ", strings.Repeat("W", 300),
		"Ünïcödé café naïve", "🙂🔥👨‍👩‍👧", "日本語", "'; DROP TABLE x; --", //nolint:gosmopolitan
		"<b>bold</b><script>x()</script>", "%s %d %n %Y %%", "\\",
		"../../etc/passwd", "\u202eevil", "a\tb", "a\u200bb\u200cc\ufeffd",
		"\u0000nul", `{{.}}{{printf "%s" .}}`, "&amp;&lt;&#0;",
		"123", "x", "[]", "{}", "null", "[null]", `{"__proto__":{}}`,
		strings.Repeat("y", 2048), "1e999", "undefined", "日本", //nolint:gosmopolitan
		`"dark"`, "dark; " + id + "=lime", "lime;dark", id + "=dark",
		"\x00", "\xff\xfe", "a\r\r\nb", "\v\f", "\u00a0", "\u0085",
		"ſ", "\u212a", "İ", "a==b", "=", ";;;", `"""`, "(((",
	} {
		f.Add(s, "")
		f.Add("", s)
	}

	f.Add("lime", "dark")
	f.Add("nope", "lime")

	f.Fuzz(func(t *testing.T, pick, cookie string) {
		app.ClearStorage()
		app.RequestThrottle = auth.RequestThrottle{}

		req := httptest.NewRequestWithContext(t.Context(),
			http.MethodGet,
			"/?"+url.Values{formFieldTheme: {pick}}.Encode(), nil)
		req.Header.Set("Cookie", id+"="+cookie)
		saved := ""
		if c, err := req.Cookie(id); err == nil {
			saved = c.Value
		}
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		_, theme, _ := strings.Cut(rr.Body.String(), `data-theme="`)
		theme, _, _ = strings.Cut(theme, `"`)
		theme = html.UnescapeString(theme)
		cookies := rr.Result().Cookies()
		written := len(cookies) > 0
		def := getDefaultTheme(app.Style.Theme)

		switch {
		case rr.Code != http.StatusOK,
			!slices.Contains(themes, theme) && theme != def &&
				(pick != "" || theme != saved),
			slices.Contains(themes, pick) && theme != pick,
			pick == "" && slices.Contains(themes, saved) && theme != saved,
			written != (pick != ""),
			written && (len(cookies) != 1 || cookies[0].Value != theme):
			t.Fatalf("pick %q, saved %q: status %d, theme %q, cookies %v",
				pick, saved, rr.Code, theme, cookies)
		}
	})
}
