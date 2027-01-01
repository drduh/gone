package util

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestRandomInt tests for a value within expected range.
func TestRandomInt(t *testing.T) {
	result := randomInt(9001)
	if result < 0 || result >= 9001 {
		t.Errorf("randomInt returned %d", result)
	}
}

// TestRandom tests for value length and uniqueness.
func TestRandom(t *testing.T) {
	lengths := []int{0, 1, 8, 16, 32, 64}
	for _, l := range lengths {
		pass := Random(l)
		if len(pass) != l {
			t.Errorf("Random(%d) returned %d, want %d",
				l, len(pass), l)
		}
	}
	pass1 := Random(20)
	pass2 := Random(20)
	if pass1 == pass2 {
		t.Error("expected different pass")
	}
}

// TestPickRandom tests for a value from list or fallback.
func TestPickRandom(t *testing.T) {
	list := []string{"foo", "bar", "zoo"}
	fallback := "bar"

	result := pickRandom(list, fallback)
	found := slices.Contains(list, result)
	if !found && result != fallback {
		t.Errorf("pickRandom returned %s", result)
	}
	result = pickRandom(nil, fallback)
	if result != fallback {
		t.Errorf("pickRandom did not return fallback (%s)", result)
	}
}

// TestFlipCoin tests for a "heads" or "tails".
func TestFlipCoin(t *testing.T) {
	result := FlipCoin()
	if result != "heads" && result != "tails" {
		t.Errorf("FlipCoin returned %s", result)
	}
}

// TestRandomName tests for three words, or one of the custom names.
func TestRandomName(t *testing.T) {
	useNames(t)

	want := regexp.MustCompile(`^[a-z]+([A-Z][a-z]+){2}$`)
	if got := RandomName(); !want.MatchString(got) {
		t.Errorf("RandomName returned %s", got)
	}

	useNames(t, "bob")

	if got := RandomName(); got != "bob" {
		t.Errorf("RandomName returned %s; want bob", got)
	}
}

// TestRandomToken tests for three words and a number despite custom names.
func TestRandomToken(t *testing.T) {
	useNames(t, "bob")

	want := regexp.MustCompile(`^[a-z]+([A-Z][a-z]+){2}[0-9]{3}$`)
	if got := RandomToken(); !want.MatchString(got) {
		t.Errorf("RandomToken returned %s", got)
	}
}

// useNames sets the custom names for one test.
func useNames(t *testing.T, names ...string) {
	t.Helper()

	saved := customNames
	customNames = names

	t.Cleanup(func() { customNames = saved })
}

// TestRandomNato tests for a value from nato list or "Bravo".
func TestRandomNato(t *testing.T) {
	result := RandomNato()
	found := slices.Contains(nato, result)
	if !found && result != "Bravo" {
		t.Errorf("RandomNato returned %s", result)
	}
}

// TestRandomNumber tests for a valid zero-padded 3-digit string.
func TestRandomNumber(t *testing.T) {
	result := RandomNumber()
	if len(result) != 3 {
		t.Errorf("RandomNumber returned %s", result)
	}
}

// TestRandomHex tests for a valid hex value.
func TestRandomHex(t *testing.T) {
	length := 32
	result := RandomHex(length)
	if len(result) != length*2 {
		t.Errorf("expected length %d, got %d",
			length*2, len(result))
	}

	for _, c := range result {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			t.Errorf("unexpected '%c' in result", c)
		}
	}

	if RandomHex(length) == result {
		t.Error("expected different hex")
	}
}

// TestGetRandom tests each random type produces output.
func TestGetRandom(t *testing.T) {
	for _, p := range []string{"coin", "hex", "id", "mask",
		"name", "nato", "number", "pass", "", "unknown"} {
		if got := GetRandom(p); got == "" {
			t.Fatalf("GetRandom(%q) empty", p)
		}
	}

	if got := GetRandom("hex"); len(got) != 64 {
		t.Fatalf("hex len = %d; want 64", len(got))
	}

	if got := GetRandom("pass"); len(got) != 32 {
		t.Fatalf("pass len = %d; want 32", len(got))
	}
}

// TestRandomID tests id length and URL-safe alphabet.
func TestRandomID(t *testing.T) {
	id := RandomID()
	if len(id) != 43 {
		t.Fatalf("len = %d; want 43", len(id))
	}

	for _, c := range id {
		if !strings.ContainsRune(
			"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_", c) {
			t.Fatalf("unexpected char %q in %q", c, id)
		}
	}

	if RandomID() == id {
		t.Fatal("expected different ids")
	}
}
