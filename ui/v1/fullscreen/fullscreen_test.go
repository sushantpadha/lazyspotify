package fullscreen

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestSplitIs60_40(t *testing.T) {
	if l, r := Split(160); l != 96 || r != 64 {
		t.Fatalf("Split(160) = %d, %d", l, r)
	}
}

func TestBarIsOneLineOfExactWidth(t *testing.T) {
	for _, w := range []int{20, 80, 160} {
		bar := Bar(w, NowPlaying{Title: "A very long title indeed", Artist: "Someone", Position: 61000, Length: 180000, Playing: true})
		if lipgloss.Width(bar) != w || lipgloss.Height(bar) != 1 {
			t.Fatalf("w=%d: bar is %dx%d", w, lipgloss.Width(bar), lipgloss.Height(bar))
		}
	}
	got := ansi.Strip(Bar(80, NowPlaying{Title: "T", Artist: "A", Position: 61000, Length: 180000, Playing: true}))
	if !strings.HasPrefix(got, "▶ T · A · 1:01 / 3:00") {
		t.Fatalf("bar = %q", got)
	}
	if got := ansi.Strip(Bar(40, NowPlaying{Title: "T", Notice: "Added to X"})); !strings.HasPrefix(got, "Added to X") {
		t.Fatalf("notice should replace the song: %q", got)
	}
}
