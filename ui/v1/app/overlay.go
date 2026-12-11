package app

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/overlay"
)

// While m.overlay is open it gets every key press and is drawn centred over
// the app. It emits overlay.SelectMsg, RemoveMsg, ConfirmMsg and CloseMsg; the
// feature that opened it receives them in its msg hook (see features.go) and
// calls closeOverlay when done. CloseMsg is handled here: the overlay is dropped.

func (m *Model) openOverlay(o *overlay.Model) { m.overlay = o }

func (m *Model) closeOverlay() { m.overlay = nil }

// overlayOpen reports whether the overlay with this ID is open.
func (m *Model) overlayOpen(id string) bool { return m.overlay != nil && m.overlay.ID() == id }

func (m *Model) handleOverlayInput(msg tea.Msg) (tea.Cmd, bool) {
	k, ok := msg.(tea.KeyPressMsg)
	if m.overlay == nil || !ok || key.Matches(k, m.keys.Quit) {
		return nil, false
	}
	if cmd, ok := m.settingsOverlayKey(k); ok {
		return cmd, true
	}
	return m.overlay.Update(k), true
}

func (m *Model) overlayLayer() *lipgloss.Layer {
	if m.overlay == nil {
		return nil
	}
	box := m.overlay.View(m.width, m.height)
	x := max(0, (m.width-lipgloss.Width(box))/2)
	y := max(0, (m.height-lipgloss.Height(box))/2)
	return lipgloss.NewLayer(box).X(x).Y(y).Z(10).ID("overlay")
}
