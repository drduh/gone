package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/drduh/gone/auth"
	"github.com/drduh/gone/storage"
)

// TestMessageGet tests reading one Message by count.
func TestMessageGet(t *testing.T) {
	app := newTestAppWithStorage()
	app.Require.MessageGet = false

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, app.Message+"/2", nil)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusOK)

	var got storage.Message
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Count != 2 || got.Data != testContentMsgs+"2" {
		t.Fatalf("got %+v; want count 2", got)
	}
}

// TestMessageGetErrors tests bad and unknown counts.
func TestMessageGetErrors(t *testing.T) {
	app := newTestAppWithStorage()
	app.Require.MessageGet = false

	cases := []struct {
		path string
		want int
	}{
		{"/0", http.StatusBadRequest},
		{"/abc", http.StatusBadRequest},
		{"/9", http.StatusNotFound},
	}

	for _, tc := range cases {
		req := httptest.NewRequestWithContext(t.Context(),
			http.MethodGet, app.Message+tc.path, nil)
		rr := serveRequest(t, app, req)
		if rr.Code != tc.want {
			t.Fatalf("%s: status = %d; want %d",
				tc.path, rr.Code, tc.want)
		}
	}
}

// TestMessageDelete tests deleting a Message by count.
func TestMessageDelete(t *testing.T) {
	app := newTestAppWithStorage()
	app.Require.MessageDelete = false

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.Message+"/delete/1", nil)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusOK)

	if len(app.Messages) != 1 || app.Messages[0].Count != 2 ||
		app.Messages[0].Data != testContentMsgs+"2" {
		t.Fatalf("messages = %+v; want 2nd kept as is",
			app.Messages)
	}

	req = httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.Message+"/delete/2", nil)
	req.Header.Set("Accept", "text/html")
	rr = serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusSeeOther)
	if len(app.Messages) != 0 {
		t.Fatal("expected no messages left")
	}
}

// TestMessageDeleteLate tests a late delete returns browsers to the index.
func TestMessageDeleteLate(t *testing.T) {
	app := newTestAppWithStorage()
	app.Require.MessageDelete = false

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.Message+"/delete/7", nil)
	req.Header.Set("Accept", "text/html")
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusSeeOther)

	if got := rr.Header().Get("Location"); got != app.Root {
		t.Fatalf("Location = %q; want %q", got, app.Root)
	}
	if len(app.Messages) != 2 {
		t.Fatal("expected messages unchanged")
	}
}

// TestMessageDeleteErrors tests bad and unknown counts.
func TestMessageDeleteErrors(t *testing.T) {
	app := newTestAppWithStorage()
	app.Require.MessageDelete = false

	cases := []struct {
		path string
		want int
	}{
		{"/delete/x", http.StatusBadRequest},
		{"/delete/7", http.StatusNotFound},
	}

	for _, tc := range cases {
		req := httptest.NewRequestWithContext(t.Context(),
			http.MethodPost, app.Message+tc.path, nil)
		rr := serveRequest(t, app, req)
		if rr.Code != tc.want {
			t.Fatalf("%s: status = %d; want %d",
				tc.path, rr.Code, tc.want)
		}
	}
	if len(app.Messages) != 2 {
		t.Fatal("expected messages unchanged")
	}
}

// TestMessageJSON tests reading all Messages as JSON.
func TestMessageJSON(t *testing.T) {
	app := newTestAppWithStorage()
	app.Require.Message = false

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, app.Message, nil)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusOK)

	var got []storage.Message
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d messages; want 2", len(got))
	}
}

// TestMessageClearBrowser tests clear redirects browsers.
func TestMessageClearBrowser(t *testing.T) {
	app := newTestAppWithStorage()
	app.Require.MessageClear = false

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.MessageClear, nil)
	req.Header.Set("Accept", "text/html")
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusSeeOther)
	if len(app.Messages) != 0 {
		t.Fatal("expected messages cleared")
	}
}

// FuzzMessageCount checks a message number in the path reads and
// deletes the stored message.
func FuzzMessageCount(f *testing.F) {
	app := newTestApp()
	app.Require.MessageGet = false
	app.Require.MessageDelete = false
	mux := newTestMux(app)

	for _, s := range []string{
		"1", "2", "3", "4", "5", "6", "+1", "01", "-0", "1e0", "0x1",
		"1 ", " 1", "1/", "1/2", "%31", "１", "٣", "1.0", "1_0",
		"9223372036854775807", "9223372036854775808",
		"-9223372036854775808", "delete", "add", "clear", ".", "..", "/",
		"0", "-5", "99999999999999999999", "1.5", " ", "2.5", "999", "",
		"   ", strings.Repeat("W", 300), "Ünïcödé café naïve", "\\",
		"../../etc/passwd", "\u202eevil", "a\tb", "NaN", "0x1F",
		"\x00", "\xff\xfe", "a\r\r\nb", "\v\f", "\u00a0", "\u0085",
		"ſ", "\u212a", "İ", "a==b", "=", ";;;", `"""`, "(((",
	} {
		f.Add(s, uint8(3))
	}

	f.Add("1", uint8(0))
	f.Add("1", uint8(1))
	f.Add("5", uint8(5))
	f.Add("6", uint8(5))

	f.Fuzz(func(t *testing.T, seg string, n uint8) {
		app.ClearStorage()
		app.RequestThrottle = auth.RequestThrottle{}

		stored := int(n % 6)
		want := make([]string, 0, stored)
		for i := range stored {
			want = append(want, "message "+strconv.Itoa(i+1))
			app.AddMessage(&storage.Message{Data: want[i]}, 0)
		}

		num, err := strconv.ParseUint(strings.TrimPrefix(seg, "+"),
			10, strconv.IntSize-1)
		count := int(num)
		code := http.StatusOK
		switch {
		case err != nil || num == 0:
			code = http.StatusBadRequest
		case count > stored:
			code = http.StatusNotFound
		}

		routed := !slices.Contains(
			[]string{"", ".", "..", "/"}, seg)
		escaped := url.PathEscape(seg)

		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequestWithContext(t.Context(),
			http.MethodGet, strings.Replace(
				app.MessageGet, "{count}", escaped, 1), nil))
		var got storage.Message
		_ = json.Unmarshal(rr.Body.Bytes(), &got)
		switch {
		case rr.Code >= http.StatusInternalServerError,
			!routed && rr.Code < http.StatusMultipleChoices,
			routed && rr.Code != code,
			rr.Code == http.StatusOK &&
				(got.Count != count || got.Data != want[count-1]):
			t.Fatalf("get %q with %d stored: status %d, %d %q",
				seg, stored, rr.Code, got.Count, got.Data)
		}

		rr = httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequestWithContext(t.Context(),
			http.MethodPost, strings.Replace(
				app.MessageDelete, "{count}", escaped, 1), nil))
		if routed && code == http.StatusOK {
			want = slices.Delete(want, count-1, count)
		}

		left := app.ListMessages()
		kept := len(left) == len(want)
		shown := make([]string, 0, len(left))
		for i, m := range left {
			kept = kept && m.Data == want[i] &&
				m.Data == "message "+strconv.Itoa(m.Count)
			shown = append(shown, strconv.Itoa(m.Count)+" "+m.Data)
		}
		if rr.Code >= http.StatusInternalServerError ||
			!routed && rr.Code < http.StatusMultipleChoices ||
			routed && rr.Code != code || !kept {
			t.Fatalf("delete %q with %d stored: status %d, left %q",
				seg, stored, rr.Code, shown)
		}
	})
}
