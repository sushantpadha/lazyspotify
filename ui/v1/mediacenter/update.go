package mediacenter

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if m.IsOpen() && m.mediaPanel.TypingActive() {
			return m.mediaPanel.Update(msg)
		}
		switch {
		case key.Matches(msg, m.keys.TogglePanel):
			m.mode = m.mode.Next()
			m.rightFocused = false
			if !m.IsOpen() {
				m.mediaPanel.CloseInfo()
			}
			return nil
		case key.Matches(msg, m.keys.ZenMode):
			m.zenMode = !m.zenMode
		}
		if !m.IsOpen() {
			return nil
		}
		if cmd, ok := m.updateFullScreen(msg); ok {
			return cmd
		}
	}
	return tea.Batch(m.mediaPanel.Update(msg), m.updatePinnedMsg(msg))
}
