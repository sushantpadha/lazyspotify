package mediacenter

import (
	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

// panelCols is the side panel width in columns. Medium is the original fixed
// 30; narrow and wide keep the spec's 30 : 40 : 50 ratio around it.
// Wide is half the screen but never so much that the cassette no longer fits
// (and never under 37).
func panelCols(screenW, playerW int) int {
	switch utils.GetConfig().UI.PanelWidth {
	case utils.PanelNarrow:
		return 22
	case utils.PanelWide:
		return max(37, min(screenW/2, screenW-playerW-2))
	}
	return 30
}

func (m *Model) View(maxW, maxH int) string {
	if m.Full() {
		return m.fullView(maxW, maxH)
	}
	m.mediaPanel.SetWide(false)
	playerView := m.player.View(m.zenMode)
	playerW, playerH := lipgloss.Size(playerView)
	var mediaList string
	listW := 0
	if m.IsOpen() {
		listW = panelCols(maxW, playerW)
		m.mediaPanel.SetSize(listW, playerH)
		mediaList = m.mediaPanel.View()
	}
	m.displayScreen.SetSize(listW+playerW, 3)
	content := lipgloss.JoinHorizontal(lipgloss.Top, mediaList, playerView)
	if !m.zenMode {
		content = lipgloss.JoinVertical(lipgloss.Left, m.displayScreen.View(), content)
	}
	v := lipgloss.NewStyle().BorderStyle(lipgloss.HiddenBorder()).Render(content)
	w, h := lipgloss.Size(v)
	if ((w > maxW) || (h > maxH)) && m.IsOpen() {
		return lipgloss.NewStyle().BorderStyle(lipgloss.HiddenBorder()).Render(mediaList)
	}
	return v
}
