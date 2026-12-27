package handlers

import (
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/drduh/gone/settings"
)

// TestParseFormInt tests parsing downloads form values.
func TestParseFormInt(t *testing.T) {
	t.Parallel()

	def := 1
	maximum := 100

	cases := []struct {
		name  string
		query string
		want  int
	}{
		{"valid", "/?downloads=5", 5},
		{"space", "/?downloads= 5  ", 5},
		{"unencoded", "/?downloads=+5", 5},
		{"encoded", "/?downloads=%2B5", 5},
		{"leading-zeros", "/?downloads=005", 5},
		{"padded", "/?downloads=%C2%A05%C2%A0", 5},
		{"missing", "/", def},
		{"invalid", "/?downloads=none", def},
		{"empty", "/?downloads=", def},
		{"zero", "/?downloads=0", def},
		{"negative", "/?downloads=-1", def},
		{"fraction", "/?downloads=3.5", def},
		{"hex", "/?downloads=0x5", def},
		{"trailing", "/?downloads=5abc", def},
		{"leading", "/?downloads=abc5", def},
		{"non-ascii", "/?downloads=%EF%BC%95", def},
		{"exceed max", "/?downloads=1000", maximum},
		{"underscore", "/?downloads=1_000", def},
		{"with-space", "/?downloads=1 000", def},
		{"only-spaces", "/?downloads=   ", def},
		{"empty-duplicate", "/?downloads=&downloads=5", def},
		{"valid-duplicate", "/?downloads=5&downloads=10", 5},
		{"upper-case", "/?Downloads=5", def},
		{"multiple", "/?duration=5m&downloads=10", 10},
		{"xlarge", "/?downloads=999999999999999999999",
			def}, // overflows int64
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req, err := http.NewRequestWithContext(t.Context(),
				http.MethodPost, tc.query, nil)
			if err != nil {
				t.Fatal(err)
			}
			got := parseFormInt(
				req, formFieldDownloads, def, maximum)
			if got != tc.want {
				t.Fatalf("parseFormInt(%q) = %d; want %d",
					tc.query, got, tc.want)
			}
		})
	}
}

// TestParseFormDuration tests parsing duration form values.
func TestParseFormDuration(t *testing.T) {
	t.Parallel()

	def := 1 * time.Hour
	maximum := 8 * 24 * time.Hour

	cases := []struct {
		name  string
		query string
		want  time.Duration
	}{
		{"valid", "/?duration=1h30m", 90 * time.Minute},
		{"space", "/?duration= 15m ", 15 * time.Minute},
		{"missing", "/", def},
		{"invalid", "/?duration=none", def},
		{"zero", "/?duration=0s", def},
		{"negative", "/?duration=-1h", def},
		{"fraction", "/?duration=1.5h", 90 * time.Minute},
		{"no-unit", "/?duration=3333", 3333 * time.Second},
		{"bad-unit", "/duration=8h", def},
		{"large", "/?duration=9999h", maximum},
		{"xlarge", "/?duration=99999999999h",
			def}, // overflows int64
		{"encoded", "/?duration=%32%34%68",
			24 * time.Hour}, // "24h" encoded
		{"encoded-plus",
			"/?duration=1h%2B30m", def}, // "1h+30m"
		{"unicode-microseconds",
			"/?duration=1500%C2%B5s", def}, // below 1s min
		{"microseconds",
			"/?duration=1500us", def}, // below 1s min
		{"leading-decimal",
			"/?duration=.5s", def}, // below 1s min
		{"overflow-boundary",
			"/?duration=2562047h47m16.854775807s", maximum},
		{"overflow-one-nanosecond",
			"/?duration=2562047h47m16.854775808s", def},
		{"tabs-and-newlines",
			"/?duration=%09%0A15m%0D%0A", 15 * time.Minute},
		{"plus-as-space",
			"/?duration=+15m+", 15 * time.Minute},
		{"duplicate-first-valid",
			"/?duration=15m&duration=2h", 15 * time.Minute},
		{"duplicate-first-invalid",
			"/?duration=invalid&duration=15m", def},
		{"compound-fraction",
			"/?duration=1h0.5m", time.Hour + 30*time.Second},
		{"minimum", "/?duration=1s", time.Second},
		{"below-minimum", "/?duration=999ms", def},
		{"subsecond", "/?duration=1ns", def},
		{"at-maximum", "/?duration=192h", maximum},
		{"case-sensitive-unit", "/?duration=15M", def},
		{"just-over-maximum", "/?duration=192h1ns", maximum},
		{"days", "/?duration=1d", 24 * time.Hour},
		{"days-over-maximum", "/?duration=30d", maximum},
		{"plus-zero", "/?duration=+0s", def},
		{"negative-zero", "/?duration=-0s", def},
		{"mixed-sign", "/?duration=1h-30m", def},
		{"embedded-nul", "/?duration=15m%00ignored", def},
		{"html", "/?duration=%3Cscript%3Ealert(1)%3C%2Fscript%3E", def},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req, err := http.NewRequestWithContext(t.Context(),
				http.MethodPost, tc.query, nil)
			if err != nil {
				t.Fatal(err)
			}

			got := parseFormDuration(req, formFieldDuration, def,
				settings.Duration{Duration: maximum})
			if got != tc.want {
				t.Fatalf("parseFormDuration(%q) = %v; want %v",
					tc.query, got, tc.want)
			}
		})
	}
}

// TestParseFormIntBounds tests default clamping and
// a disabled maximum.
func TestParseFormIntBounds(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, "/?downloads=5", nil)

	if got := parseFormInt(req, formFieldDownloads, 1, 0); got != 0 {
		t.Fatalf("no maximum = %d; want 0", got)
	}
	if got := parseFormInt(req, formFieldDownloads, -1, 3); got != 3 {
		t.Fatalf("over maximum = %d; want 3", got)
	}

	req = httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, "/", nil)
	if got := parseFormInt(req, formFieldDownloads, -1, 3); got != 0 {
		t.Fatalf("negative default = %d; want 0", got)
	}
	if got := parseFormInt(req, formFieldDownloads, 9, 3); got != 3 {
		t.Fatalf("default over maximum = %d; want 3", got)
	}
}

// TestParseFormDurationBounds tests default clamping.
func TestParseFormDurationBounds(t *testing.T) {
	maximum := settings.Duration{Duration: time.Hour}

	for _, query := range []string{"/", "/?duration=none"} {
		req := httptest.NewRequestWithContext(t.Context(),
			http.MethodGet, query, nil)

		got := parseFormDuration(req, formFieldDuration,
			300*time.Hour, maximum)
		if got != time.Hour {
			t.Fatalf("%q: default over maximum = %v; want %v",
				query, got, time.Hour)
		}
	}
}

// FuzzParseForm checks form counts and durations for any valid settings.
func FuzzParseForm(f *testing.F) {
	for _, s := range []string{
		"0", "-0", "-5", "2.5", "999", "1e309", "NaN", "-Infinity",
		"0x1F", "1,000", " 7 ", "٣", "５", strings.Repeat("9", 40),
		"2147483648", "-9223372036854775809", "1h", "-1h", "0s",
		"1ns", "999999h", "1.5h", "9223372036854775807ns", "1h1h",
		"P1D", "192h1ns", "", " ", "\t", "  \n  ", "😀🎉👍🏽 ok",
		"\x00", "\xff\xfe", "a\r\r\nb", "\v\f", "\u00a0", "\u0085",
		"ſ", "\u212a", "İ", "a==b", "=", ";;;", `"""`, "(((",
	} {
		f.Add(s, uint32(1), uint32(100), uint64(5*time.Minute),
			uint64(192*time.Hour))
	}

	f.Add("7", uint32(9), uint32(3), uint64(300*time.Hour), uint64(time.Hour))
	f.Add("1s", uint32(1), uint32(1), uint64(time.Second), uint64(1))
	f.Add("5", uint32(math.MaxUint32), uint32(math.MaxUint32),
		uint64(math.MaxInt64), uint64(math.MaxInt64))

	f.Fuzz(func(t *testing.T, text string,
		defCount, maxCount uint32, defDur, maxDur uint64) {
		def, maximum := max(int(defCount), 1), max(int(maxCount), 1)
		defD := max(time.Duration(min(defDur, math.MaxInt64)), 1)
		maxD := max(time.Duration(min(maxDur, math.MaxInt64)), 1)
		r := &http.Request{Form: url.Values{
			formFieldDownloads: {text},
			formFieldDuration:  {text},
		}}

		count := parseFormInt(r, formFieldDownloads, def, maximum)
		n, err := strconv.ParseUint(strings.TrimPrefix(
			strings.TrimSpace(text), "+"), 10, strconv.IntSize-1)
		valid := err == nil && n > 0
		switch {
		case count > maximum, count < 1,
			!valid && count != min(def, maximum),
			valid && count != min(int(n), maximum):
			t.Fatalf("count %q (default %d, maximum %d): %d",
				text, def, maximum, count)
		}

		dur := parseFormDuration(r, formFieldDuration,
			defD, settings.Duration{Duration: maxD})
		d, err := settings.ParseDuration(strings.TrimSpace(text))
		valid = err == nil && d >= time.Second
		switch {
		case dur > maxD, dur < 1,
			!valid && dur != min(defD, maxD),
			valid && dur != min(d, maxD):
			t.Fatalf("duration %q (default %v, maximum %v): %v",
				text, defD, maxD, dur)
		}
	})
}
