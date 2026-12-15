package config

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// captureStdout returns what fn writes to stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	orig := os.Stdout
	os.Stdout = w
	fn()
	os.Stdout = orig
	_ = w.Close()

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	return string(out)
}

// TestLoadFatalJSON tests startup errors are logged as JSON.
func TestLoadFatalJSON(t *testing.T) {
	dir := t.TempDir()

	badLog := filepath.Join(dir, "badLog.json")
	data, err := json.Marshal(map[string]any{
		"audit": map[string]string{
			"logFilename": filepath.Join(dir, "missing", "gone.log"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(badLog, data, 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		path    string
		message string
	}{
		{"missing settings", filepath.Join(dir, "missing.json"),
			"failed loading settings"},
		{"missing log folder", badLog,
			"failed starting auditor"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exitCode := stubExit(t)

			orig := pathConfig
			pathConfig = tt.path
			t.Cleanup(func() { pathConfig = orig })

			out := captureStdout(t, func() {
				if Load() != nil {
					t.Error("expected no App")
				}
			})

			if *exitCode != 1 {
				t.Fatalf("expected exit 1, got %d", *exitCode)
			}

			var event struct {
				Level   string            `json:"level"`
				Message string            `json:"message"`
				Data    map[string]string `json:"data"`
			}
			if err := json.Unmarshal([]byte(out), &event); err != nil {
				t.Fatalf("expected JSON, got %q: %v", out, err)
			}
			if event.Level != "ERROR" ||
				event.Message != tt.message ||
				event.Data["error"] == "" {
				t.Fatalf("unexpected event: %q", out)
			}
		})
	}
}
