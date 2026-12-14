package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"net/url"
	"strings"
	"testing"

	"github.com/drduh/gone/auth"
	"github.com/drduh/gone/storage"
)

// TestUploadFileTooLarge test file uploads exceeding size limit.
func TestUploadFileTooLarge(t *testing.T) {
	app := newTestApp()
	app.Require.Upload = false

	reqBody := strings.NewReader("upload_test")
	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.Upload, reqBody)
	req.ContentLength = (app.FileLimits.SizeEachMb << 20) + 1
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusRequestEntityTooLarge)

	var resp map[string]string
	if err := json.Unmarshal(
		rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp["error"] != app.FileSize {
		t.Fatalf("expected error %q, got %q",
			app.FileSize, resp["error"])
	}
}

// TestUploadNoFile tests uploads without a file selected.
func TestUploadNoFile(t *testing.T) {
	app := newTestApp()
	app.Require.Upload = false

	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.Upload, &b)
	req.Header.Set("Content-Type",
		mw.FormDataContentType())
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusBadRequest)

	var resp map[string]string
	if err := json.Unmarshal(
		rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp["error"] != app.Form {
		t.Fatalf("expected error %q, got %q",
			app.Form, resp["error"])
	}
}

// TestUploadSuccess tests successful file uploads.
func TestUploadSuccess(t *testing.T) {
	app := newTestApp()
	app.Require.Upload = false

	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	fw, err := mw.CreateFormFile("file", "upload_test.txt")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := fw.Write([]byte("hello world")); err != nil {
		t.Fatalf("write file content: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.Upload, &b)
	req.Header.Set("Content-Type",
		mw.FormDataContentType())
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusOK)

	var uploads []storage.File
	if err := json.Unmarshal(
		rr.Body.Bytes(), &uploads); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if len(uploads) != 1 {
		t.Fatalf("expected 1 upload, got %d",
			len(uploads))
	}

	if uploads[0].Name != "upload_test.txt" {
		t.Fatalf("expected filename %q, got %q",
			"upload_test.txt", uploads[0].Name)
	}

	f := app.Files[uploads[0].ID]
	if uploads[0].ID == "" || f == nil {
		t.Fatalf("upload %q not stored by id", uploads[0].ID)
	}

	const sum = "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9"
	if f.Bytes != 11 || f.Length != "11" || f.Sum != sum ||
		f.Type != "text/plain; charset=utf-8" {
		t.Fatalf("got: bytes %d, length %q, sum %q, type %q",
			f.Bytes, f.Length, f.Sum, f.Type)
	}
}

// TestUploadDeny tests denied Upload requests.
func TestUploadDeny(t *testing.T) {
	app := newTestApp()
	app.Require.Upload = true

	reqBody := strings.NewReader("upload_test")
	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.Upload, reqBody)
	rr := serveDeniedRequest(t, app, req)
	assertDenied(t, rr, app.Deny)

	if len(app.Files) != 0 {
		t.Fatalf("expected no files uploaded, got %d",
			len(app.Files))
	}
}

// TestUploadTooManyFiles tests the selected files limit.
func TestUploadTooManyFiles(t *testing.T) {
	app := newTestApp()
	app.Require.Upload = false
	app.FileLimits.MaxSelectFiles = 1

	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	for _, name := range []string{"a.txt", "b.txt"} {
		fw, err := mw.CreateFormFile("file", name)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := fw.Write([]byte("x")); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.Upload, &b)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusBadRequest)
	if !strings.Contains(rr.Body.String(), app.UploadCount) {
		t.Fatalf("body = %q", rr.Body.String())
	}
}

// TestUploadTotalLimit tests the total stored size limit.
func TestUploadTotalLimit(t *testing.T) {
	app := newTestAppWithStorage()
	app.Require.Upload = false
	app.FileLimits.SizeEachMb = 2
	app.FileLimits.SizeTotalMb = 1

	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	fw, err := mw.CreateFormFile("file", "big.bin")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := fw.Write(bytes.Repeat([]byte("x"),
		1_000_000)); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.Upload, &b)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusRequestEntityTooLarge)
	if !strings.Contains(rr.Body.String(), app.FileSizeAll) {
		t.Fatalf("body = %q", rr.Body.String())
	}
}

// TestUploadNotMultipart tests a non-multipart body.
func TestUploadNotMultipart(t *testing.T) {
	app := newTestApp()
	app.Require.Upload = false

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.Upload, strings.NewReader("file=x"))
	req.Header.Set("Content-Type", formContentType)
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusBadRequest)
}

// TestUploadBrowser tests browser uploads redirect.
func TestUploadBrowser(t *testing.T) {
	app := newTestApp()
	app.Require.Upload = false

	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	fw, err := mw.CreateFormFile("file", "a.txt")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := fw.Write([]byte("x")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost, app.Upload, &b)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Accept", "text/html")
	rr := serveRequest(t, app, req)
	assertStatus(t, rr, http.StatusSeeOther)
	if len(app.Files) != 1 {
		t.Fatalf("files = %d; want 1", len(app.Files))
	}
}

// FuzzUpload checks an upload stores exactly was sent.
func FuzzUpload(f *testing.F) {
	app := newTestApp()
	app.Require.Upload = false
	app.FileLimits.SizeEachMb = 1
	app.FileLimits.SizeTotalMb = 2
	mux := newTestMux(app)

	limit := app.GetMaxFileBytes()
	total := app.GetMaxTotalFilesBytes()
	full := make([]byte, total)

	build := func(raw bool, files, layout uint8, boundary, names,
		downloads, duration string, content []byte) ([]byte, string) {
		if raw {
			return content, mime.FormatMediaType("multipart/form-data",
				map[string]string{"boundary": boundary})
		}

		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		if mw.SetBoundary(boundary) != nil {
			_ = mw.SetBoundary("boundary")
		}

		fields := func() {
			if layout&2 != 0 {
				_ = mw.WriteField(formFieldDownloads, downloads)
				_ = mw.WriteField(formFieldDuration, duration)
			}
			if layout&4 != 0 {
				_ = mw.WriteField(formFieldDownloads, "2")
				_ = mw.WriteField(formFieldDuration, "2h")
			}
		}

		if layout&1 == 0 {
			fields()
		}

		n := int(files % 13)
		list := strings.Split(names, "|")
		for i := range n {
			name := list[i%len(list)]
			disp := mime.FormatMediaType("form-data",
				map[string]string{"name": "file", "filename": name})
			if (int(layout>>3)+i)%2 == 1 {
				var enc strings.Builder
				for _, c := range []byte(name) {
					fmt.Fprintf(&enc, "%%%02X", c)
				}
				disp = `form-data; name="file"; filename*=UTF-8''` +
					enc.String()
			}

			part, _ := mw.CreatePart(textproto.MIMEHeader{
				"Content-Disposition": {disp},
				"Content-Type":        {"application/octet-stream"},
			})
			_, _ = part.Write(content[i*len(content)/n : (i+1)*len(content)/n])
		}

		if layout&1 != 0 {
			fields()
		}
		_ = mw.Close()

		return body.Bytes(), mw.FormDataContentType()
	}

	monkey := strings.Join([]string{
		"empty.json", "object.json", "garbage.json", "binary.bin",
		"emoji.txt", "résumé 😀.txt", strings.Repeat("a", 120) + ".txt",
		strings.Repeat("x", 250), "at-limit.bin", `<b>&amp;'"q.html`,
		"\u202etxt.exe", "😀😀😀", ".hidden", " spaced .txt ",
		"tab\tname.txt", "image.svg",
	}, "|")
	edges := strings.Join([]string{
		"../../etc/passwd", `C:\x\y.txt`, "/abs/x.txt", "dir/", ".", "..",
		"", "\x00", "\xff\xfe", "a\r\r\nb", "\v\f", "\u00a0", "\u0085",
		"ſ", "\u212a", "İ", "a==b", "=", ";;;", `"""`, "(((",
	}, "|")
	part := "--B\r\nContent-Disposition: form-data; name=\"file\"; " +
		"filename=\"a.txt\"\r\n\r\nhello\r\n"
	for _, s := range []struct {
		raw                        bool
		files, layout              uint8
		boundary, names, down, dur string
		content                    string
	}{
		{false, 1, 0, "boundary", "a.txt", "", "", "hello world"},
		{false, 2, 0b0110, "b", "file.txt|file.txt", "5", "1h",
			"<script>alert(1)</script>"},
		{false, 3, 0b1011, "x", monkey, "999", "999999h",
			"{\"a\": [1, 2,, }} \x00\xff"},
		{false, 12, 0b0011, strings.Repeat("x", 70), edges, "0", "-1h",
			strings.Repeat("\x00\x7f\xff", 100)},
		{false, 11, 0b1110, strings.Repeat("x", 71), monkey, "-1", "1e309",
			"0123456789"},
		{false, 10, 0b0010, "a b", edges, "1e309", "1ns", "abc"},
		{false, 0, 0b0110, `"q"`, "", "", "", ""},
		{true, 0, 0, "B", "", "", "", part + "--B--\r\n"},
		{true, 0, 0, "B", "", "", "", part + part + "--B--\r\n"},
		{true, 0, 0, "B", "", "", "", part},
		{true, 0, 0, "B", "", "", "", "preamble\r\n" + part + "--B--\r\nepilogue"},
		{true, 0, 0, "B", "", "", "", strings.Replace(part,
			`filename="a.txt"`, `filename=""`, 1) + "--B--\r\n"},
		{true, 0, 0, "B", "", "", "", strings.Replace(part,
			`name="file"`, `name="other"`, 1) + "--B--\r\n"},
		{true, 0, 0, "B", "", "", "", strings.Replace(part,
			`filename="a.txt"`, "filename=\"a\r\nX: y.txt\"", 1) + "--B--\r\n"},
		{true, 0, 0, "B", "", "", "", strings.Replace(part,
			`filename="a.txt"`, `filename*=UTF-8''%E2%80%AEa.txt`, 1) +
			"--B--\r\n"},
		{true, 0, 0, "B", "", "", "", "--B--\r\n"},
		{true, 0, 0, "", "", "", "", part + "--B--\r\n"},
		{true, 0, 0, "B", "", "", "", ""},
	} {
		f.Add(s.raw, s.files, s.layout, uint32(total), s.boundary, s.names,
			s.down, s.dur, []byte(s.content))
	}

	f.Add(false, uint8(1), uint8(0), uint32(10), "boundary", "a.txt", "",
		"", []byte("hello world"))
	over, _ := build(false, 1, 0, "boundary", "big.bin", "", "", nil)
	for _, n := range []int{int(limit) - len(over), int(limit) - len(over) + 1} {
		f.Add(false, uint8(1), uint8(0), uint32(total), "boundary",
			"big.bin", "", "", bytes.Repeat([]byte("x"), n))
	}
	f.Add(false, uint8(2), uint8(0), uint32(total), "boundary",
		"a.bin|b.bin", "", "", bytes.Repeat([]byte("y"), 1_200_000))

	f.Fuzz(func(t *testing.T, raw bool, files, layout uint8, room uint32,
		boundary, names, downloads, duration string, content []byte) {
		app.ClearStorage()
		app.RequestThrottle = auth.RequestThrottle{}

		stored := max(total-int64(room), 0)
		app.AddFiles([]*storage.File{{ID: "1stored", Name: "stored.bin",
			Data: full[:stored], Bytes: int(stored)}}, 0)

		body, ct := build(raw, files, layout, boundary, names,
			downloads, duration, content)

		want := http.StatusOK
		var form *multipart.Form
		if int64(len(body)) > limit {
			want = http.StatusRequestEntityTooLarge
		} else {
			_, params, err := mime.ParseMediaType(ct)
			if err == nil {
				form, err = multipart.NewReader(bytes.NewReader(body),
					params["boundary"]).ReadForm(limit)
			}
			if err != nil {
				form, want = nil, http.StatusBadRequest
			}
		}

		var parts []*multipart.FileHeader
		if form != nil {
			defer func() { _ = form.RemoveAll() }()
			var size int64
			for _, headers := range form.File {
				for _, fh := range headers {
					size += fh.Size
				}
			}

			parts = form.File["file"]
			switch {
			case stored+size > total:
				want = http.StatusRequestEntityTooLarge
			case len(parts) == 0 ||
				len(parts) > app.FileLimits.MaxSelectFiles:
				want = http.StatusBadRequest
			}
		}

		req := httptest.NewRequestWithContext(t.Context(),
			http.MethodPost, app.Upload, bytes.NewReader(body))
		req.Header.Set("Content-Type", ct)
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)
		if req.MultipartForm != nil {
			_ = req.MultipartForm.RemoveAll()
		}

		if rr.Code != want || int64(app.FilesBytes()) > total {
			t.Fatalf("%d-byte body, %d files: status %d, want %d; "+
				"%d bytes stored", len(body), len(parts), rr.Code, want,
				app.FilesBytes())
		}

		if want != http.StatusOK {
			if len(app.Files) != 1 || app.Files["1stored"] == nil {
				t.Fatalf("refused upload left %d files", len(app.Files))
			}
			return
		}

		var got []storage.File
		_ = json.Unmarshal(rr.Body.Bytes(), &got)
		if len(got) != len(parts) || len(app.Files) != 1+len(parts) {
			t.Fatalf("%d files sent, %d answered, %d stored",
				len(parts), len(got), len(app.Files)-1)
		}

		first := url.Values{}
		for _, k := range []string{formFieldDownloads, formFieldDuration} {
			if v := form.Value[k]; len(v) > 0 {
				first.Set(k, v[0])
			}
		}
		r := &http.Request{Form: first}
		allow := parseFormInt(r, formFieldDownloads,
			app.Downloads, app.FileLimits.MaxDownloads)
		life := parseFormDuration(r, formFieldDuration,
			app.Expiration.Duration, app.FileLimits.MaxDuration)
		for i, fh := range parts {
			p, err := fh.Open()
			if err != nil {
				t.Fatal(err)
			}
			data, _ := io.ReadAll(p)
			_ = p.Close()

			file := app.Files[got[i].ID]
			if file == nil {
				t.Fatalf("file %d %q not stored", i, fh.Filename)
			}

			name := storage.SanitizeName(fh.Filename,
				app.FileLimits.NameExtraChars, app.FileLimits.NameLength)
			if file.Name != name || !bytes.Equal(file.Data, data) ||
				file.Allow != allow || file.Duration != life {
				t.Fatalf("file %d %q: stored %q, %d bytes, %d downloads, "+
					"%v; want %q, %d, %d, %v", i, fh.Filename, file.Name,
					len(file.Data), file.Allow, file.Duration, name,
					len(data), allow, life)
			}
		}
	})
}
