// Package fullscreen draws the full-screen workspace: browser on the left,
// pinned playlist on the right, a one-line now-playing bar at the bottom.
package fullscreen

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/theme"
)

// HintNoPin is shown in the right column while nothing is pinned.
const HintNoPin = "press t on a playlist to pin it"

// Split divides w columns 60/40 between the browser and the pinned column.
func Split(w int) (left, right int) {
	left = w * 60 / 100
	return left, w - left
}

// NowPlaying is what the bottom bar shows. Notice, when set, replaces it.
type NowPlaying struct {
	Title, Artist    string
	Position, Length int // ms
	Playing          bool
	Notice           string
}

// Bar is the one-line now-playing bar, exactly w columns wide.
func Bar(w int, np NowPlaying) string {
	line := np.Notice
	switch {
	case line != "":
	case np.Title == "":
		line = "Nothing playing"
	default:
		state := "⏸"
		if np.Playing {
			state = "▶"
		}
		line = fmt.Sprintf("%s %s · %s · %s / %s", state, np.Title, np.Artist, clock(np.Position), clock(np.Length))
		line += " " + progress(w-lipgloss.Width(line)-1, np.Position, np.Length)
	}
	return lipgloss.NewStyle().Foreground(theme.Current().Text).Width(w).Render(ansi.Truncate(line, w, "…"))
}

func clock(ms int) string {
	s := max(ms, 0) / 1000
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// progress is a bar of n cells; empty when there is no room for a useful one.
func progress(n, pos, length int) string {
	if n < 6 || length <= 0 {
		return ""
	}
	n = min(n, 30)
	done := min(n, max(0, pos*n/length))
	bar := ""
	for i := range n {
		if i < done {
			bar += "━"
		} else {
			bar += "─"
		}
	}
	return bar
}

// Column draws the right column: shell is the empty bordered box, title sits
// on its top edge, body fills the inside from the second row.
func Column(shell, title, body string, w int, focused bool) string {
	style := lipgloss.NewStyle().Foreground(theme.Current().Muted)
	if focused {
		style = lipgloss.NewStyle().Foreground(theme.Current().Accent).Bold(true)
	}
	t := style.Render(title)
	return lipgloss.NewCompositor(
		lipgloss.NewLayer(shell).ID("shell"),
		lipgloss.NewLayer(t).X(max(0, w/2-lipgloss.Width(t)/2)).Y(0).ID("title"),
		lipgloss.NewLayer(body).X(1).Y(1).ID("body"),
	).Render()
}

// Hint centres msg in a w x h box, for a column with nothing to list.
func Hint(msg string, w, h int) string {
	return lipgloss.NewStyle().Foreground(theme.Current().Muted).Width(w).Height(h).Align(lipgloss.Center, lipgloss.Center).Render(msg)
}

// Compose puts the columns side by side with the bar underneath.
func Compose(left, right, bar string) string {
	return lipgloss.JoinVertical(lipgloss.Left, lipgloss.JoinHorizontal(lipgloss.Top, left, right), bar)
}
