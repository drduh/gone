package settings

import (
	"encoding/json"
	"testing"
	"time"
)

// TestDurationUnmarshal tests interval string parsing.
func TestDurationUnmarshal(t *testing.T) {
	cases := []struct {
		in   string
		want time.Duration
		err  bool
	}{
		{`"10"`, 10 * time.Second, false},
		{`"30m"`, 30 * time.Minute, false},
		{`"2h"`, 2 * time.Hour, false},
		{`"soon"`, 0, true},
		{`10`, 0, true},
	}

	for _, tc := range cases {
		var d Duration

		err := json.Unmarshal([]byte(tc.in), &d)
		if (err != nil) != tc.err {
			t.Fatalf("%s: err = %v; want error %v",
				tc.in, err, tc.err)
		}

		if d.GetDuration() != tc.want {
			t.Fatalf("%s: got %v; want %v",
				tc.in, d.Duration, tc.want)
		}
	}
}

// TestParseDuration tests days and bare seconds on top of Go durations.
func TestParseDuration(t *testing.T) {
	for in, want := range map[string]time.Duration{
		"2d":      48 * time.Hour,
		"1d12h":   36 * time.Hour,
		"3600":    time.Hour,
		"90m":     90 * time.Minute,
		"1.5h":    90 * time.Minute,
		"106751d": 106751 * 24 * time.Hour,
	} {
		if got, err := ParseDuration(in); err != nil || got != want {
			t.Errorf("%q = %v, %v; want %v", in, got, err, want)
		}
	}

	for _, in := range []string{
		"", "d", "-1d", "+1d", "1.5d", "1h2d", "1d1d", "1dd", "1d5",
		"1d-1h", "1d+1h", "1_0d", "106752d", "4294967295d",
		"4294967296d", "99999999999999999999d",
	} {
		if got, err := ParseDuration(in); err == nil {
			t.Errorf("%q = %v; want an error", in, got)
		}
	}
}
