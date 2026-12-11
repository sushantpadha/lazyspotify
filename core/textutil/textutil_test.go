package textutil

import (
	"strings"
	"testing"
)

var samples = []string{
	"hello world", "🎵 song 🎵", "👨‍👩‍👧 family 👨‍👩‍👧", "日本語のタイトル",
	"café au lait", "café au lait", "mix 日本 🎵 é 👨‍👩‍👧 end",
	"\x1b[31m日本語🎵red\x1b[0m",
}

func TestTruncateNeverOverflowsOrSplits(t *testing.T) {
	for _, s := range samples {
		for cells := 0; cells <= Width(s)+2; cells++ {
			got := Truncate(s, cells)
			if w := Width(got); w > cells {
				t.Errorf("Truncate(%q,%d)=%q width %d", s, cells, got, w)
			}
			if Width(s) <= cells && got != s {
				t.Errorf("Truncate(%q,%d) changed a fitting string: %q", s, cells, got)
			}
			if Width(s) > cells && cells > 0 && !strings.Contains(got, Ellipsis) {
				t.Errorf("Truncate(%q,%d)=%q lacks ellipsis", s, cells, got)
			}
			// Every kept grapheme must be a whole grapheme of the source.
			plain := strings.TrimSuffix(stripANSI(got), Ellipsis)
			if !strings.HasPrefix(stripANSI(s), plain) {
				t.Errorf("Truncate(%q,%d)=%q is not a grapheme prefix", s, cells, got)
			}
		}
	}
}

func TestWidth(t *testing.T) {
	for s, want := range map[string]int{
		"abc": 3, "🎵": 2, "👨‍👩‍👧": 2, "日本語": 6, "é": 1, "é": 1,
	} {
		if got := Width(s); got != want {
			t.Errorf("Width(%q)=%d want %d", s, got, want)
		}
	}
}

func TestPadRight(t *testing.T) {
	if got := PadRight("日本", 6); got != "日本  " || Width(got) != 6 {
		t.Errorf("got %q", got)
	}
	if got := PadRight("abcdef", 3); got != "abcdef" {
		t.Errorf("got %q", got)
	}
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func TestTruncateKeepsClusterWhole(t *testing.T) {
	if got := Truncate("café au", 5); got != "café…" && got != "caf…" {
		t.Errorf("combining split: %q", got)
	}
	if got := Truncate("👨‍👩‍👧👨‍👩‍👧", 3); got != "👨‍👩‍👧…" && Width(got) > 3 {
		t.Errorf("zwj split: %q", got)
	}
	for _, c := range []string{"‍", "́"} {
		if got := Truncate("ab🎵cd", 4); strings.HasSuffix(strings.TrimSuffix(got, Ellipsis), c) {
			t.Errorf("dangling joiner: %q", got)
		}
	}
}
