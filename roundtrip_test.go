package scbedit

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestRoundTripFixtures parses each .scb in /home/hrich, serializes it back,
// and asserts byte equality. The fixtures are absolute paths because they are
// not committed with the package.
func TestRoundTripFixtures(t *testing.T) {
	paths := []string{
		"/home/hrich/MultiplayerScripts.scb",
		"/home/hrich/script.scb",
		"/home/hrich/SkirmishScripts.scb",
	}
	for _, p := range paths {
		p := p
		t.Run(filepath.Base(p), func(t *testing.T) {
			orig, err := os.ReadFile(p)
			if err != nil {
				t.Skipf("fixture %s missing: %v", p, err)
			}
			f, err := Parse(orig)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			out, err := f.Bytes()
			if err != nil {
				t.Fatalf("serialize: %v", err)
			}
			if !bytes.Equal(orig, out) {
				dumpDiff(t, p, orig, out)
				t.Fatalf("round-trip mismatch (in=%d bytes, out=%d bytes)", len(orig), len(out))
			}
		})
	}
}

func dumpDiff(t *testing.T, label string, a, b []byte) {
	t.Helper()
	min := len(a)
	if len(b) < min {
		min = len(b)
	}
	for i := 0; i < min; i++ {
		if a[i] != b[i] {
			lo := i - 16
			if lo < 0 {
				lo = 0
			}
			hiA := i + 32
			if hiA > len(a) {
				hiA = len(a)
			}
			hiB := i + 32
			if hiB > len(b) {
				hiB = len(b)
			}
			t.Logf("%s: first byte differs at offset %#x (got %#x want %#x)", label, i, b[i], a[i])
			t.Logf("  want bytes [%#x..%#x]: % x", lo, hiA-1, a[lo:hiA])
			t.Logf("  got  bytes [%#x..%#x]: % x", lo, hiB-1, b[lo:hiB])
			return
		}
	}
	if len(a) != len(b) {
		t.Logf("%s: lengths differ (want %d, got %d) but common prefix matches", label, len(a), len(b))
	}
}
