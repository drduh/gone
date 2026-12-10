package settings

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMalformedJSON tests loading invalid JSON fails.
func TestMalformedJSON(t *testing.T) {
	var s Settings

	in := []byte(`{"port": 8080`)
	if err := loadSettings(in, &s); err == nil {
		t.Fatalf("expected error for malformed data, got nil")
	}
}

// TestTrailingData tests loading extra data fails.
func TestTrailingData(t *testing.T) {
	s := validSettings(t)

	in := []byte(`{"serverPort": 8080} {"serverPort": 9090}`)
	if err := loadSettings(in, &s); err == nil {
		t.Fatalf("expected error for trailing data, got nil")
	}
}

// TestWrongTypePort tests loading port as string fails.
func TestWrongTypePort(t *testing.T) {
	s := validSettings(t)

	in := []byte(`{"serverPort":"8080"}`)
	if err := loadSettings(in, &s); err == nil {
		t.Fatalf("expected error for wrong type, got nil")
	}
}

// TestTypoField tests loading invalid fields fails.
func TestTypoField(t *testing.T) {
	s := validSettings(t)

	in := []byte(`{"prot": 8080}`)
	if err := loadSettings(in, &s); err == nil {
		t.Fatalf("expected error for unknown field, got nil")
	}
}

// TestTypoNestedField tests loading invalid nested fields fails.
func TestTypoNestedField(t *testing.T) {
	s := validSettings(t)

	in := []byte(`{"audit":{"logFil":"gone.log"}}`)
	if err := loadSettings(in, &s); err == nil {
		t.Fatalf("expected error for unknown nested field, got nil")
	}
}

// TestMergeSettings tests loading settings to override defaults.
func TestMergeSettings(t *testing.T) {
	var s Settings

	if err := loadSettings(defaultSettings, &s); err != nil {
		t.Fatalf("error loading default settings: %v", err)
	}

	if err := loadSettings([]byte(`{"showBuild": false}`), &s); err != nil {
		t.Fatalf("error loading override settings: %v", err)
	}
	if s.ShowBuild != false {
		t.Fatalf("expected showBuild:false, got %v", s.ShowBuild)
	}
}

// TestLoadFile tests a settings file overrides defaults.
func TestLoadFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	in := []byte(`{"serverPort": 8081, "paths": {"msg": ""}}`)
	if err := os.WriteFile(path, in, 0o600); err != nil {
		t.Fatalf("error writing settings file: %v", err)
	}

	s, err := Load(path)
	if err != nil {
		t.Fatalf("error loading settings file: %v", err)
	}
	if s.ServerPort != 8081 || s.Message != "" {
		t.Fatalf("file not applied: port %d, msg path %q",
			s.ServerPort, s.Message)
	}

	defaults, err := Load("")
	if err != nil {
		t.Fatalf("error loading default settings: %v", err)
	}
	if s.ServerAddr != defaults.ServerAddr ||
		s.MessageAdd != defaults.MessageAdd {
		t.Fatalf("defaults lost: addr %q, msgAdd path %q",
			s.ServerAddr, s.MessageAdd)
	}
}

// TestLoadFileMissing tests loading a missing file fails.
func TestLoadFileMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	if _, err := Load(path); err == nil {
		t.Fatalf("expected error for missing file, got nil")
	}
}
