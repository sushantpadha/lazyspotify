package mediapanel

import tea "charm.land/bubbletea/v2"

// SetWide gives the focused list the full-screen row layout (or takes it back).
func (m *Model) SetWide(on bool) { m.activePanel().activeList().SetWide(on) }

// NextPanel moves to the next library tab (PL, TR, AL, AR, RE).
func (m *Model) NextPanel() tea.Cmd { return m.activateNextPanel() }
