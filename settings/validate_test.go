package settings

import (
	"errors"
	"testing"
)

// TestInvalidAddr tests loading invalid address value.
func TestInvalidAddr(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
	}{
		{name: "empty string",
			in: []byte(`{"serverAddr":"   "}`)},
		{name: "hostname",
			in: []byte(`{"serverAddr":"localhost"}`)},
		{name: "ipv4 out of valid range",
			in: []byte(`{"serverAddr":"123.456.789.1"}`)},
		{name: "ipv4 incomplete",
			in: []byte(`{"serverAddr":"127.0.0"}`)},
		{name: "ipv4 with port",
			in: []byte(`{"serverAddr":"127.0.0.1:8080"}`)},
		{name: "cidr notation",
			in: []byte(`{"serverAddr":"127.0.0.1/24"}`)},
		{name: "ipv6 with brackets",
			in: []byte(`{"serverAddr":"[::1]"}`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s Settings

			if err := loadSettings(defaultSettings, &s); err != nil {
				t.Fatalf("error loading default settings: %v", err)
			}

			err := loadSettings(tt.in, &s)
			if err == nil {
				t.Fatal("expected server address error")
			}
		})
	}
}

// TestInvalidPort tests loading invalid port value.
func TestInvalidPort(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
	}{
		{name: "port zero",
			in: []byte(`{"serverPort":0}`)},
		{name: "port negative",
			in: []byte(`{"serverPort":-1}`)},
		{name: "port out of valid range",
			in: []byte(`{"serverPort":90001}`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s Settings

			if err := loadSettings(defaultSettings, &s); err != nil {
				t.Fatalf("error loading default settings: %v", err)
			}

			err := loadSettings(tt.in, &s)
			if err == nil {
				t.Fatal("expected server port error")
			}
		})
	}
}

// TestMissingTimeFormat tests loading without a time format.
func TestMissingTimeFormat(t *testing.T) {
	var s Settings

	if err := loadSettings(defaultSettings, &s); err != nil {
		t.Fatalf("error loading default settings: %v", err)
	}

	in := []byte(`{"audit":{"timeFormat":""}}`)
	if err := loadSettings(in, &s); err == nil {
		t.Fatal("expected missing audit time format error")
	}
}

// TestInvalidTarpitDelay tests loading invalid tarpit delay.
func TestInvalidTarpitDelay(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
	}{
		{name: "negative seconds",
			in: []byte(`{"auth":{"tarpitDelay":"-1s"}}`)},
		{name: "negative numeric shorthand",
			in: []byte(`{"auth":{"tarpitDelay":"invalid"}}`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s Settings

			if err := loadSettings(defaultSettings, &s); err != nil {
				t.Fatalf("error loading default settings: %v", err)
			}

			if err := loadSettings(tt.in, &s); err == nil {
				t.Fatal("expected tarpit delay error")
			}
		})
	}
}

// TestInvalidContentLimits tests loading invalid content limits.
func TestInvalidContentLimits(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
	}{
		{name: "file name length zero",
			in: []byte(`{"limit":{"fileLimits":{"nameLength":0}}}`)},
		{name: "file name length negative",
			in: []byte(`{"limit":{"fileLimits":{"nameLength":-1}}}`)},
		{name: "message length zero",
			in: []byte(`{"limit":{"messageLimits":{"lengthChars":0}}}`)},
		{name: "message length negative",
			in: []byte(`{"limit":{"messageLimits":{"lengthChars":-1}}}`)},
		{name: "wall length zero",
			in: []byte(`{"limit":{"wallLimits":{"lengthChars":0}}}`)},
		{name: "wall length negative",
			in: []byte(`{"limit":{"wallLimits":{"lengthChars":-1}}}`)},
		{name: "expiry check zero",
			in: []byte(`{"limit":{"fileLimits":{"expiryCheck":"0"}}}`)},
		{name: "expiry check negative",
			in: []byte(`{"limit":{"fileLimits":{"expiryCheck":"-1s"}}}`)},
		{name: "max select files zero",
			in: []byte(`{"limit":{"fileLimits":{"maxSelectFiles":0}}}`)},
		{name: "random count zero",
			in: []byte(`{"limit":{"randomLimits":{"strCount":0}}}`)},
		{name: "random count negative",
			in: []byte(`{"limit":{"randomLimits":{"strCount":-1}}}`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s Settings

			if err := loadSettings(defaultSettings, &s); err != nil {
				t.Fatalf("error loading default settings: %v", err)
			}

			err := loadSettings(tt.in, &s)
			if err == nil {
				t.Fatal("expected invalid content limits error")
			}
		})
	}
}

// validSettings returns embedded defaults for mutation.
func validSettings(t *testing.T) Settings {
	t.Helper()

	s, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	return s
}

// TestValidateShutdown tests the shutdown timeout.
func TestValidateShutdown(t *testing.T) {
	s := validSettings(t)
	s.Shutdown.Duration = -1
	if err := s.Validate(); !errors.Is(err, errTimeoutShutdown) {
		t.Fatalf("Validate = %v; want %v", err, errTimeoutShutdown)
	}

	s.Shutdown.Duration = 0
	if err := s.Validate(); err != nil {
		t.Fatalf("Validate with 0 (stop immediately): %v", err)
	}
}

// TestInvalidPaths tests each path rule rejects a bad path.
func TestInvalidPaths(t *testing.T) {
	tests := []struct {
		name string
		set  func(p *Paths)
		want error
	}{
		{"no leading slash",
			func(p *Paths) { p.List = "list" }, errPathSlash},
		{"dot dot segment",
			func(p *Paths) { p.Static = "/a/../b" }, errPathSegment},
		{"empty segment",
			func(p *Paths) { p.Static = "/a//b" }, errPathSegment},
		{"space in segment",
			func(p *Paths) { p.Static = "/a b" }, errPathSegment},
		{"count outside message paths",
			func(p *Paths) { p.Status = "/s/{count}" }, errPathSegment},
		{"root for non-root",
			func(p *Paths) { p.Status = "/" }, errPathRoot},
		{"duplicate",
			func(p *Paths) { p.Status = p.List }, errPathUnique},
		{"no count",
			func(p *Paths) { p.MessageGet = "/msg/one" }, errPathCount},
		{"two counts",
			func(p *Paths) { p.MessageDelete = "/d/{count}/{count}" },
			errPathCount},
		{"prefix without trailing slash",
			func(p *Paths) { p.Download = "/download" }, errPathPrefix},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := validSettings(t)
			tt.set(&s.Paths)
			if err := s.Validate(); !errors.Is(err, tt.want) {
				t.Fatalf("Validate = %v; want %v", err, tt.want)
			}
		})
	}
}

// TestValidateEdges tests lowest and highest allowed values pass.
func TestValidateEdges(t *testing.T) {
	tests := []struct {
		name string
		set  func(s *Settings)
	}{
		{"port 1",
			func(s *Settings) { s.ServerPort = 1 }},
		{"port 65535",
			func(s *Settings) { s.ServerPort = 65535 }},
		{"tarpit 0",
			func(s *Settings) { s.TarpitDelay.Duration = 0 }},
		{"read timeout 0",
			func(s *Settings) { s.Read.Duration = 0 }},
		{"write timeout 0",
			func(s *Settings) { s.Write.Duration = 0 }},
		{"idle timeout 1ns",
			func(s *Settings) { s.Idle.Duration = 1 }},
		{"header timeout 1ns",
			func(s *Settings) { s.ReadHeader.Duration = 1 }},
		{"duration 1ns",
			func(s *Settings) { s.Expiration.Duration = 1 }},
		{"max duration 1ns",
			func(s *Settings) { s.FileLimits.MaxDuration.Duration = 1 }},
		{"expiry check 1ns",
			func(s *Settings) { s.FileLimits.ExpiryCheck.Duration = 1 }},
		{"downloads 1",
			func(s *Settings) { s.Downloads = 1 }},
		{"reqs per minute 1",
			func(s *Settings) { s.ReqsPerMinute = 1 }},
		{"max downloads 1",
			func(s *Settings) { s.FileLimits.MaxDownloads = 1 }},
		{"name length 1",
			func(s *Settings) { s.FileLimits.NameLength = 1 }},
		{"max select files 1",
			func(s *Settings) { s.FileLimits.MaxSelectFiles = 1 }},
		{"message length 1",
			func(s *Settings) { s.MessageLimits.LengthChars = 1 }},
		{"random count 1",
			func(s *Settings) { s.RandomLimits.StrCount = 1 }},
		{"wall length 1",
			func(s *Settings) { s.WallLimits.LengthChars = 1 }},
		{"file size 1MB",
			func(s *Settings) { s.FileLimits.SizeEachMb = 1 }},
		{"total size 1MB",
			func(s *Settings) { s.FileLimits.SizeTotalMb = 1 }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := validSettings(t)
			tt.set(&s)
			if err := s.Validate(); err != nil {
				t.Fatalf("Validate = %v; want nil", err)
			}
		})
	}
}
