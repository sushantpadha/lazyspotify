// Package textutil measures, truncates and pads text by terminal cells.
// It is grapheme-aware (ZWJ emoji, CJK, combining marks) and ANSI-safe, so it
// can be used on styled strings.
package textutil

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Ellipsis is appended when Truncate cuts a string.
const Ellipsis = "…"

// Width returns the display width of s in terminal cells.
func Width(s string) int { return ansi.StringWidth(s) }

// Truncate cuts s to at most cells cells, never splitting a grapheme, and
// ends it with an ellipsis when something was cut.
func Truncate(s string, cells int) string {
	if cells <= 0 {
		return ""
	}
	return ansi.Truncate(s, cells, Ellipsis)
}

// PadRight pads s with spaces to cells cells. Wider strings are left as is.
func PadRight(s string, cells int) string {
	if w := Width(s); w < cells {
		return s + strings.Repeat(" ", cells-w)
	}
	return s
}
