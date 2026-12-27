package settings

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/drduh/gone/util"
)

const defaultInterval = "s" // seconds

// Duration wraps time.Duration for parsing time interval strings.
type Duration struct {
	time.Duration
}

// GetDuration converts a Duration to time.Duration.
func (d *Duration) GetDuration() time.Duration {
	return d.Duration
}

// UnmarshalJSON parses strings like "10", "10s", "30m", "20h", "2d".
func (d *Duration) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("failed parsing duration json: %w", err)
	}

	duration, err := ParseDuration(s)
	if err != nil {
		return fmt.Errorf("failed parsing duration string: %w", err)
	}

	d.Duration = duration

	return nil
}

// ParseDuration parses Go durations, leading days ("1d12h") and bare seconds.
func ParseDuration(s string) (time.Duration, error) {
	if util.IsNumeric(s) {
		s += defaultInterval
	}

	days, rest, _ := strings.Cut(s, "d")
	if n, err := strconv.ParseUint(days, 10, 32); err == nil {
		s = strconv.FormatUint(n*24, 10) + "h" + rest
	}

	return time.ParseDuration(s)
}
