package util

import "testing"

// TestMask tests assignment of unique address masks.
func TestGetMask(t *testing.T) {
	tests := []struct {
		addr         string
		addrWithPort string
	}{
		{"198.51.100.10", "198.51.100.10:8080"},
		{"198.51.100.8", "198.51.100.8:8080"},
		{"2001:db8::1", "[2001:db8::1]:8080"},
		{"127.0.0.1", "127.0.0.1:8080"},
		{"0.0.0.0", "0.0.0.0:8080"},
		{"255.255.255.255", "255.255.255.255:8080"},
		{"::1", "[::1]:8080"},
	}

	seen := make(map[string]string)

	for _, tc := range tests {
		mask1 := GetMask(tc.addr, false)
		if mask1 != GetMask(tc.addr, false) {
			t.Errorf("%q: expected same mask", tc.addr)
		}

		mask2 := GetMask(tc.addr, true)
		if mask1 == mask2 {
			t.Errorf("%q: expected new mask", tc.addr)
		}

		if GetMaskAddr(tc.addrWithPort, false) != mask2 {
			t.Errorf("%q: expected same mask", tc.addr)
		}

		for _, prev := range seen {
			if mask2 == prev {
				t.Errorf("%q: expected new mask, got %q",
					tc.addr, mask2)
			}
		}
		seen[tc.addr] = mask2
	}
}

// TestGetMaskInvalid tests assignment of masks to
// invalid input.
func TestGetMaskInvalid(t *testing.T) {
	tests := []string{
		"",
		"notanaddress",
		"127.o.O.1",
	}

	unknownMask := ""

	for _, addr := range tests {
		mask := GetMaskAddr(addr, false)
		if unknownMask == "" {
			unknownMask = mask
		} else if mask != unknownMask {
			t.Errorf("%q: expected same mask, got %q/%q",
				addr, mask, unknownMask)
		}
	}
}

// TestGetMaskBadType tests a corrupt map entry is reported.
func TestGetMaskBadType(t *testing.T) {
	masks.Store("bad", 42)
	if got := GetMask("bad", false); got != "maskError" {
		t.Fatalf("got %q; want maskError", got)
	}

	masks.Delete("bad")
}
