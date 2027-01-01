package util

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// errReader fails after the first read.
type errReader struct{ n int }

func (r *errReader) Read(p []byte) (int, error) {
	if r.n > 0 {
		return 0, errors.New("read fail")
	}

	r.n++

	return copy(p, "one\n"), nil
}

// TestWords tests the word list is as long as its strength
// needs, with no repeats and nothing hard to type.
func TestWords(t *testing.T) {
	const want = 2048

	plain := regexp.MustCompile(`^[a-z]{3,10}$`)
	seen := make(map[string]bool)

	for _, w := range words {
		if seen[w] {
			t.Errorf("%q is listed twice", w)
		}

		if !plain.MatchString(w) {
			t.Errorf("%q is not a plain word", w)
		}

		seen[w] = true
	}

	if len(seen) != want {
		t.Errorf("%d words; want %d", len(seen), want)
	}
}

// TestLoadNamesReadError tests a failing reader gives no names.
func TestLoadNamesReadError(t *testing.T) {
	if got := loadNamesFromReader(&errReader{}); got != nil {
		t.Fatalf("got %v; want none", got)
	}
}

func setupNames(t *testing.T, dir, filename, content string) {
	t.Helper()

	path := filepath.Join(dir, filename)

	if content == "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			t.Fatalf("setupNames remove %s: %v", path, err)
		}

		return
	}

	err := os.WriteFile(path, []byte(content), 0o600)
	if err != nil {
		t.Fatalf("setupNames write %s: %v", path, err)
	}
}

// TestLoadNames tests loading names from various files.
func TestLoadNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		content  string
		filename string
		result   []string
	}{
		{
			name:    "empty file",
			content: "",
			result:  nil,
		},
		{
			name:    "newlines only",
			content: "\n\n",
			result:  nil,
		},
		{
			name:    "basic",
			content: "foo\nbar123\nZoo\n",
			result:  []string{"foo", "bar123", "Zoo"},
		},
		{
			name:    "mix empty lines",
			content: "foo\n\nbar\n\n",
			result:  []string{"foo", "bar"},
		},
		{
			name:    "spaces trimmed",
			content: "  foo  \n bar\n  zoo ",
			result:  []string{"foo", "bar", "zoo"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			filename := "names.txt"
			setupNames(t, dir, filename, tc.content)

			got := loadNames(dir, filename)
			if !slices.Equal(got, tc.result) {
				t.Errorf("%s: got %v, want %v",
					tc.name, got, tc.result)
			}
		})
	}
}

// TestLoadNamesMissingFile tests a missing file gives no names.
func TestLoadNamesMissingFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	got := loadNames(dir, "does-not-exist.txt")
	if got != nil {
		t.Errorf("expected no names, got %v", got)
	}
}
