package displayscreen

import (
	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/theme"
)

const idleDisplay = "Lazyspotify: The cutest terminal music player"

type Model struct {
	width        int
	height       int
	display      string
	scrollOffset int
	styles       styles
}

type styles struct {
	panel   lipgloss.Style
	primary lipgloss.Style
	accent  lipgloss.Style
	muted   lipgloss.Style
	marquee lipgloss.Style
}

func NewModel() Model {
	return Model{display: idleDisplay, styles: newStyles()}
}

// Restyle re-applies the current theme after a live theme change.
func (m *Model) Restyle() { m.styles = newStyles() }

func newStyles() styles {
	return styles{
		panel: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(theme.Current().AccentDim).
			Foreground(theme.Current().Text),
		primary: lipgloss.NewStyle().Foreground(theme.Current().Title).Bold(true),
		accent:  lipgloss.NewStyle().Foreground(theme.Current().Accent),
		muted:   lipgloss.NewStyle().Foreground(theme.Current().Text),
		marquee: lipgloss.NewStyle().Foreground(theme.Current().Accent).Bold(true),
	}
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *Model) SetDisplay(s string) {
	m.display = s
	m.scrollOffset = 0
}
