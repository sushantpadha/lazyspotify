package mediapanel

// Restyle re-applies the current theme to everything built at construction:
// panel styles, the search input and every list in every panel's stack.
func (m *Model) Restyle() {
	m.styles = defaultStyles()
	in := newSearchInput()
	in.SetValue(m.searchInput.Value())
	in.SetWidth(m.searchInput.Width())
	if m.searchInput.Focused() {
		in.Focus()
	}
	m.searchInput = in
	for i := range m.panels {
		for j := range m.panels[i].lists.Items {
			m.panels[i].lists.Items[j].Restyle()
		}
	}
}

// Shell is the empty bordered box of a w x h column, styled like the panel.
func Shell(w, h int) string {
	return panelStyle().Width(w).Height(h).Render("")
}
