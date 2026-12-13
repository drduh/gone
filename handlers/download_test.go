package handlers

import (
	"bytes"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/drduh/gone/auth"
	"github.com/drduh/gone/storage"
)

// TestDownloadServe tests successful download.
func TestDownloadServe(t *testing.T) {
	app := newTestAppWithStorage()
	app.Require.Download = false

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, app.Download+"?name=file1", nil)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusOK)
}

// TestDownloadMissingFilename tests requests
// without a filename provided.
func TestDownloadMissingFilename(t *testing.T) {
	app := newTestApp()
	app.Require.Download = false

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, app.Download, nil)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusNotFound)
}

// TestDownloadFileNotFound tests requests to
// download a File not found in Storage.
func TestDownloadFileNotFound(t *testing.T) {
	app := newTestApp()
	app.Require.Download = false

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, app.Download+"?name=none.txt", nil)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusNotFound)
}

// TestDownloadDeny tests denied requests to
// download a File.
func TestDownloadDeny(t *testing.T) {
	app := newTestApp()
	app.Require.Download = true

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, app.Download, nil)
	rr := serveDeniedRequest(t, app, req)
	assertDenied(t, rr, app.Deny)
}

// TestDownloadLastExpires tests a File is removed once
// its download limit is met, counted before serving.
func TestDownloadLastExpires(t *testing.T) {
	app := newTestAppWithStorage()
	app.Require.Download = false
	app.Files["12345"].Allow = 1

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, app.Download+"12345", nil)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusOK)

	if _, ok := app.Files["12345"]; ok {
		t.Fatal("expected file1 removed after last download")
	}

	rr = serveRequest(t, app, httptest.NewRequestWithContext(
		t.Context(), http.MethodGet, app.Download+"12345", nil))
	assertStatus(t, rr, http.StatusNotFound)
}

// TestDownloadConcurrentLimit tests only one of many
// concurrent requests gets the last allowed download.
func TestDownloadConcurrentLimit(t *testing.T) {
	app := newTestAppWithStorage()
	app.Require.Download = false
	app.Files["12345"].Allow = 1

	const n = 20
	codes := make(chan int, n)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			req := httptest.NewRequestWithContext(t.Context(),
				http.MethodGet, app.Download+"12345", nil)
			codes <- serveRequest(t, app, req).Code
		})
	}
	wg.Wait()
	close(codes)

	served := 0
	for code := range codes {
		if code == http.StatusOK {
			served++
		}
	}
	if served != 1 {
		t.Fatalf("served %d downloads; want 1", served)
	}
}

// FuzzDownload checks a download by id or name serves one
// file and counts it once, or gives 404.
func FuzzDownload(f *testing.F) {
	app := newTestApp()
	app.Require.Download = false
	mux := newTestMux(app)

	ids := []string{
		"1" + strings.Repeat("A", 43),
		"1" + strings.Repeat("b", 42) + "-",
		"1" + strings.Repeat("9", 42) + "_",
	}
	data := [][]byte{
		nil, []byte("<script>alert(1)</script>"),
		[]byte(strings.Repeat("\x00\x7f\xff", 100)),
	}

	for _, s := range []string{
		ids[0], ids[1], ids[2], ids[0][:43], ids[0] + "x", "file.txt",
		"file0.txt", "file1.txt", "file2.txt", "", ".", "..", "/",
		"file.txt/", "/file.txt", "FILE.TXT", " file.txt", "file.txt ",
		"%66ile.txt", "file%2Etxt", "file.txt\x00", "missing",
		"../../etc/passwd", "../../go.mod", strings.Repeat("A", 300),
		"empty.json", "garbage.json", "résumé 😀.txt",
		strings.Repeat("a", 120) + ".txt", strings.Repeat("x", 250),
		`<b>&amp;'"q.html`, "\u202etxt.exe", "😀😀😀", ".hidden",
		" spaced .txt ", "tab\tname.txt", "image.svg",
		"\x00", "\xff\xfe", "a\r\r\nb", "\v\f", "\u00a0", "\u0085",
		"ſ", "\u212a", "İ", "a==b", "=", ";;;", `"""`, "(((",
	} {
		for way := range uint8(3) {
			f.Add(s, way, uint8(0b10_01_00), uint16(0))
		}
	}

	f.Add("file.txt", uint8(0), uint8(0b01_01_01), uint16(0b1010_1001_0110))
	f.Add(ids[0], uint8(1), uint8(0b10_10_10), uint16(0b0110_1010_1010))
	f.Add("file1.txt", uint8(2), uint8(0b11_11_11), uint16(0b0001_0110_1010))

	f.Fuzz(func(t *testing.T, query string, way, layout uint8,
		limits uint16) {
		app.ClearStorage()
		app.RequestThrottle = auth.RequestThrottle{}

		names := make([]string, len(ids))
		allow := make([]int, len(ids))
		before := make([]int, len(ids))
		files := make([]*storage.File, len(ids))
		for i := range ids {
			raw := []string{query, "file.txt", ids[(i+1)%len(ids)],
				"file" + strconv.Itoa(i) + ".txt"}[layout>>(2*i)&3]
			names[i] = storage.SanitizeName(raw,
				app.FileLimits.NameExtraChars, app.FileLimits.NameLength)
			allow[i] = 1 + int(limits>>(4*i)&3)%3
			before[i] = int(limits>>(4*i+2)&3) % allow[i]

			files[i] = &storage.File{Name: names[i], Data: data[i]}
			files[i].Scan()
			files[i].ID = ids[i]
			files[i].Allow, files[i].Count = allow[i], before[i]
			files[i].Duration = time.Hour
			files[i].UploadTime = time.Now()
		}
		app.AddFiles(files, 0)

		var req *http.Request
		switch way % 3 {
		case 0:
			req = httptest.NewRequestWithContext(t.Context(),
				http.MethodGet, app.Download+url.PathEscape(query), nil)
		case 1:
			req = httptest.NewRequestWithContext(t.Context(),
				http.MethodGet, app.Download+"?"+
					url.Values{"name": {query}}.Encode(), nil)
		default:
			req = httptest.NewRequestWithContext(t.Context(),
				http.MethodPost, app.Download, strings.NewReader(
					url.Values{"name": {query}}.Encode()))
			req.Header.Set("Content-Type", formContentType)
		}
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		matched := slices.Contains(ids, query) ||
			slices.Contains(names, query)
		routed := way%3 != 0 || query != "." && query != ".."
		served := -1
		if rr.Code == http.StatusOK {
			served = slices.IndexFunc(data, func(d []byte) bool {
				return bytes.Equal(d, rr.Body.Bytes())
			})
		}
		disposition, params, err := mime.ParseMediaType(
			rr.Header().Get("Content-Disposition"))

		switch {
		case !routed && rr.Code/100 != 3,
			routed && matched != (rr.Code == http.StatusOK),
			routed && !matched && rr.Code != http.StatusNotFound,
			rr.Code == http.StatusOK && (served < 0 ||
				ids[served] != query && names[served] != query ||
				slices.Contains(ids, query) && ids[served] != query),
			rr.Code == http.StatusOK && (err != nil ||
				disposition != "attachment" ||
				params["filename"] != names[served] ||
				rr.Header().Get("Content-Length") !=
					strconv.Itoa(len(data[served])) ||
				rr.Header().Get("X-Content-Type-Options") != "nosniff"):
			t.Fatalf("%q way %d, names %q: status %d, served %d, headers %v",
				query, way%3, names, rr.Code, served, rr.Header())
		}

		for i, id := range ids {
			got, want := -1, before[i]
			if file, ok := app.Files[id]; ok {
				got = file.Count
			}
			if i == served && want+1 < allow[i] {
				want++
			} else if i == served {
				want = -1
			}

			if got != want {
				t.Fatalf("%q way %d: file %d (served %d) has %d "+
					"of %d downloads; want %d",
					query, way%3, i, served, got, allow[i], want)
			}
		}
	})
}
