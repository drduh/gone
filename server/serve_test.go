package server

import (
	"errors"
	"testing"
)

// TestNewServer tests HTTP server setup.
func TestNewServer(t *testing.T) {
	app := newTestApp(nil)
	srv := newServer(app)

	if srv == nil {
		t.Fatal("new server is nil")
	}
	if srv.Handler == nil {
		t.Fatal("server handler is nil")
	}
	if srv.Addr != app.GetAddr() {
		t.Fatalf("addr = %q, want %q",
			srv.Addr, app.GetAddr())
	}
}

// TestServeTLSFiles tests unpaired TLS files are refused.
func TestServeTLSFiles(t *testing.T) {
	for _, files := range [][2]string{
		{"cert.pem", ""},
		{"", "key.pem"},
	} {
		app := newTestApp(nil)
		app.CertFile, app.KeyFile = files[0], files[1]

		if err := Serve(app); !errors.Is(err, errTLSMissingFiles) {
			t.Fatalf("files %q: err = %v, want %v",
				files, err, errTLSMissingFiles)
		}
	}
}
