package config

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/drduh/gone/storage"
)

var testTime = time.Date(
	2026, 12, 31, 12, 0, 0, 0, time.UTC)

// stubNow sets fixed time for tests.
func stubNow(t *testing.T, now time.Time) {
	t.Helper()
	orig := funcNow
	funcNow = func() time.Time { return now }
	t.Cleanup(func() { funcNow = orig })
}

// stubExit records exit codes for tests.
func stubExit(t *testing.T) *int {
	t.Helper()
	orig := funcExit
	code := -1
	funcExit = func(c int) { code = c }
	t.Cleanup(func() { funcExit = orig })
	return &code
}

// TestSetStart tests start time assignment.
func TestSetStart(t *testing.T) {
	stubNow(t, testTime)
	a := &App{}
	a.Start()
	if !a.StartTime.Equal(testTime) {
		t.Fatalf("expected StartTime %v, got %v",
			testTime, a.StartTime)
	}
}

// TestUptime tests various uptime logging.
func TestUptime(t *testing.T) {
	tests := []struct {
		name      string
		startTime time.Time
		now       time.Time
		want      string
	}{
		{
			name:      "zero start time",
			startTime: time.Time{},
			now:       testTime,
			want:      "0s",
		},
		{
			name:      "round duration",
			startTime: testTime,
			now: testTime.Add(
				3*time.Second + 200*time.Millisecond),
			want: "3s",
		},
		{
			name:      "future start time",
			startTime: testTime.Add(180 * time.Second),
			now:       testTime,
			want:      "0s",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stubNow(t, tt.now)

			a := &App{StartTime: tt.startTime}
			if got := a.Uptime(); got != tt.want {
				t.Fatalf("expected uptime %q, got %q",
					tt.want, got)
			}
		})
	}
}

// TestStop tests stop with log.
func TestStop(t *testing.T) {
	stubNow(t, testTime.Add(2*time.Second))
	exitCode := stubExit(t)

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	a := &App{StartTime: testTime, Log: logger}
	a.Files = map[string]*storage.File{"id": {ID: "id"}}
	a.Messages = []*storage.Message{{Count: 1, Data: "hi"}}
	a.WallContent = "wall"

	a.Stop("test")
	if *exitCode != 0 {
		t.Fatalf("expected exit 0, got %d",
			*exitCode)
	}
	if len(a.Files) != 0 || len(a.Messages) != 0 ||
		a.WallContent != "" {
		t.Fatal("expected storage cleared on stop")
	}

	out := buf.String()
	for _, want := range []string{
		"stopping application",
		"reason=test",
		"uptime=2s",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output should have %q, got %q",
				want, out)
		}
	}
}

// TestStopServer tests Stop drains the server with the
// configured timeout and logs an incomplete drain.
func TestStopServer(t *testing.T) {
	stubNow(t, testTime)
	exitCode := stubExit(t)

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	a := &App{StartTime: testTime, Log: logger}
	a.Shutdown.Duration = 3 * time.Second

	var gotDeadline bool
	a.StopServer = func(ctx context.Context) error {
		_, gotDeadline = ctx.Deadline()
		return errors.New("drain timeout")
	}

	a.Stop("test")
	if *exitCode != 0 {
		t.Fatalf("expected exit 0, got %d", *exitCode)
	}
	if !gotDeadline {
		t.Fatal("expected deadline on stop context")
	}
	if !strings.Contains(buf.String(), "server stop incomplete") {
		t.Fatalf("expected drain warning, got %q", buf.String())
	}
}

// TestStopNilLog tests stops without log.
func TestStopNilLog(t *testing.T) {
	stubNow(t, testTime.Add(1*time.Second))
	exitCode := stubExit(t)

	a := &App{
		StartTime: testTime,
		Log:       nil,
	}

	a.Stop("test")
	if *exitCode != 0 {
		t.Fatalf("expected exit 0, got %d",
			*exitCode)
	}
}
