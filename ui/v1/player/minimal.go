package player

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/theme"
)

// reelGlyphs are the minimal cassette's reels, one per spoke frame, so they
// turn with the same animation as the classic cassette.
var reelGlyphs = [...]string{"◐", "◓", "◑", "◒"}

// SetTitle sets the track title the minimal cassette shows.
func (m *Model) SetTitle(title string) { m.title = title }

func minimalCassette() bool { return utils.GetConfig().UI.Cassette == utils.CassetteMinimal }

// minimalView is the three-row cassette: reel strip, title, progress.
func (c *cassette) minimalView(title string, width int) string {
	width-- // one column of margin on the left, like the buttons
	t := theme.Current()
	reel := lipgloss.NewStyle().Foreground(t.Reel).Render(reelGlyphs[c.spokeLeft.currentFrame%len(reelGlyphs)])
	tape := lipgloss.NewStyle().Foreground(t.Tape).Render(strings.Repeat("━", max(width-4, 0)))
	if title == "" {
		title = "Nothing playing"
	}
	title = lipgloss.NewStyle().Foreground(t.Title).Bold(true).Render(ansi.Truncate(title, width, "…"))
	lines := []string{reel + " " + tape + " " + reel, title, cassetteStatusIndicator(c.playerStatus)}
	return lipgloss.NewStyle().PaddingLeft(1).Width(width + 1).Align(lipgloss.Center).Render(strings.Join(lines, "\n"))
}
