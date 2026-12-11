package medialist

import (
	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/theme"
)

func (m Model) View() string {
	listWidth := m.width - 4
	listHeight := m.height - 1
	footer := ""
	filterLine := m.filterView()
	if filterLine != "" {
		listHeight--
	}
	if m.pager.TotalPages > 1 && filterLine == "" {
		footer = lipgloss.NewStyle().Foreground(theme.Current().Muted).Render(m.pager.View())
	}
	if listHeight < 1 {
		listHeight = 1
	}
	m.list.SetSize(listWidth, listHeight)
	if m.state == Loading {
		m.list.Title = "Loading..."
		m.list.SetItems(nil)
	}
	if footer == "" {
		return withFilterLine(filterLine, m.list.View())
	}
	layers := []*lipgloss.Layer{
		lipgloss.NewLayer(m.list.View()).ID("list"),
		lipgloss.NewLayer(footer).X(listWidth/2 - lipgloss.Width(footer)/2).Y(listHeight - lipgloss.Height(footer)).ID("footer"),
	}
	composed := lipgloss.NewCompositor(layers...)
	return composed.Render()
}
