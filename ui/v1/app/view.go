package app

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/theme"
)

func (m *Model) View() tea.View {
	helpStyle := lipgloss.NewStyle().Foreground(theme.Current().Muted)
	if m.fatalErr != nil {
		title := lipgloss.NewStyle().Bold(true).Foreground(theme.Current().Error).Render("Error")
		message := lipgloss.NewStyle().MarginTop(1).Align(lipgloss.Center).Render(fmt.Sprintf("%v", m.fatalErr))
		hint := lipgloss.NewStyle().MarginTop(1).Foreground(theme.Current().Muted).Render("Exiting...")
		content := lipgloss.JoinVertical(lipgloss.Center, title, message, hint)
		view := lipgloss.NewStyle().Width(m.width).Height(m.height).Align(lipgloss.Center, lipgloss.Center).Render(content)
		return tea.NewView(view)
	}
	if m.authModel != nil && m.authModel.State() < 2 {
		return m.authModel.View()
	}
	if m.deviceAuth != nil {
		return tea.NewView(m.deviceAuthView())
	}
	if m.startup.Waiting() || m.startup.Crashed() {
		return tea.NewView(m.startup.View(m.width, m.height))
	}

	mediaCenterView := m.mediaCenter.View(m.width, m.height)
	helpKeys := m.keys.WithMediaPanelOpen(m.mediaCenter.IsOpen()).WithInfoOpen(m.mediaCenter.InfoOpen())
	helpKeys.Visualizer = m.visualizer.HelpBinding(helpKeys.Visualizer)
	helpKeys.Lyrics = m.lyrics.HelpBinding(helpKeys.Lyrics)
	helpLine := helpStyle.Width(m.width).Align(lipgloss.Center).Render(m.help.View(helpKeys))
	if m.viewportTooSmall(mediaCenterView, helpLine) {
		m.visualizer.View(m.width, 0) // no room: lets the visualizer stop cava
		return tea.NewView(m.smallViewportView(mediaCenterView, helpLine))
	}
	modelView := lipgloss.NewStyle().Width(m.width).Height(m.height).Align(lipgloss.Center, lipgloss.Center).Render(mediaCenterView)
	layers := []*lipgloss.Layer{
		lipgloss.NewLayer(modelView).ID("model"),
	}
	helpRows := 0
	if !m.mediaCenter.IsZenMode() {
		helpRows = lipgloss.Height(helpLine)
		layers = append(layers, lipgloss.NewLayer(helpLine).Y(m.height-helpRows).ID("help"))
	}
	stripRows := 0
	if strip := m.visualizer.View(m.width, (m.height-lipgloss.Height(mediaCenterView))/2-helpRows); strip != "" {
		stripRows = lipgloss.Height(strip)
		layers = append(layers, lipgloss.NewLayer(strip).Y(m.height-helpRows-stripRows).ID("visualizer"))
	}
	if layer := m.lyricsLayer(mediaCenterView, helpRows+stripRows); layer != nil {
		layers = append(layers, layer)
	}
	if layer := m.overlayLayer(); layer != nil {
		layers = append(layers, layer)
	}
	return tea.NewView(lipgloss.NewCompositor(layers...).Render())
}

func (m *Model) viewportTooSmall(mediaCenterView, helpLine string) bool {
	if m.width <= 0 || m.height <= 0 {
		return false
	}
	requiredWidth := lipgloss.Width(mediaCenterView)
	requiredHeight := lipgloss.Height(mediaCenterView) + lipgloss.Height(helpLine)
	return m.width < requiredWidth || m.height < requiredHeight
}

func (m *Model) smallViewportView(mediaCenterView, helpLine string) string {
	requiredWidth := lipgloss.Width(mediaCenterView)
	requiredHeight := lipgloss.Height(mediaCenterView) + lipgloss.Height(helpLine)
	message := lipgloss.JoinVertical(
		lipgloss.Center,
		"terminal size too small",
		lipgloss.NewStyle().Foreground(theme.Current().Muted).Render(
			fmt.Sprintf("need at least %dx%d", requiredWidth, requiredHeight),
		),
	)
	return lipgloss.NewStyle().
		Width(m.width).
		Height(m.height).
		Align(lipgloss.Center, lipgloss.Center).
		Render(message)
}
