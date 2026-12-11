package mediapanel

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

// TypingActive is true while a text input has the keyboard, so global
// shortcuts must not see the keys.
func (m *Model) TypingActive() bool {
	return m.searchFocused || m.activePanel().activeList().FilterFocused()
}

func (m *Model) startFilter() tea.Cmd {
	l := m.activePanel().activeList()
	cmd := l.BeginFilter()
	if l.NeedsFullLoad() {
		req := l.FullLoadRequest()
		cmd = tea.Batch(cmd, func() tea.Msg { return req })
	}
	m.syncInfoContent(true)
	return cmd
}

func (m *Model) clearFilter() tea.Cmd {
	cmd := m.activePanel().activeList().ClearFilter()
	m.syncInfoContent(true)
	return cmd
}

func (m *Model) updateFilterInput(msg tea.KeyPressMsg) tea.Cmd {
	l := m.activePanel().activeList()
	switch {
	case key.Matches(msg, m.keys.Cancel):
		return m.clearFilter()
	case key.Matches(msg, m.keys.Select):
		l.BlurFilter()
		return m.activePanel().Update(msg, m.keys)
	case msg.String() == "up" || msg.String() == "down":
		cmd := l.Update(msg)
		m.syncInfoContent(true)
		return cmd
	}
	cmd := l.FilterKey(msg)
	m.syncInfoContent(true)
	return cmd
}
