package mediacenter

import (
	"slices"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/fullscreen"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/mediapanel"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/workspace"
)

func (m *Model) Mode() workspace.Mode { return m.mode }

func (m *Model) SetMode(mode workspace.Mode) { m.mode = mode }

// Full is true while the two-column view is on screen. Zen keeps meaning
// "only the player", so it takes the layout back to the side view.
func (m *Model) Full() bool { return m.mode == workspace.Full && !m.zenMode }

// Pin makes uri the target playlist; the app then asks for its tracks.
func (m *Model) Pin(uri, name string) tea.Cmd {
	m.pinned.Set(uri, name)
	return m.pinned.StartLoading()
}

// Pinned is the target playlist, "" when nothing is pinned.
func (m *Model) Pinned() (uri, name string) { return m.pinned.URI, m.pinned.Name }

func (m *Model) SetPinnedContent(entities []common.Entity) tea.Cmd {
	return m.pinned.SetContent(entities)
}

// rightActive: the pinned column has the keyboard.
func (m *Model) rightActive() bool {
	return m.Full() && m.rightFocused && m.pinned.URI != ""
}

// pinnedKeys are the keys the right column's list understands.
var pinnedKeys = []string{"up", "down", "j", "k", "pgup", "pgdown", "home", "end", "g", "G"}

// updateFullScreen handles the keys that are new in full screen: tab moves
// between the columns (shift+tab cycles the library tabs while a playlist is
// pinned), and the right column takes the list keys.
func (m *Model) updateFullScreen(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if !m.Full() {
		return nil, false
	}
	pinned := m.pinned.URI != ""
	switch {
	case pinned && key.Matches(msg, m.keys.CycleLibrary):
		m.rightFocused = !m.rightFocused
		return nil, true
	case pinned && msg.String() == "shift+tab":
		m.rightFocused = false
		return m.mediaPanel.NextPanel(), true
	case !m.rightActive():
		return nil, false
	case key.Matches(msg, m.keys.Select):
		e, ok := m.pinned.Selected()
		if !ok {
			return nil, true
		}
		req := common.MediaRequest{Kind: common.PlayTrack, PanelKind: common.Tracks, EntityURI: e.ID, ContextURI: m.pinned.URI, ContextName: m.pinned.Name}
		return func() tea.Msg { return req }, true
	case slices.Contains(pinnedKeys, msg.String()):
		return m.pinned.Update(msg), true
	}
	return nil, true // the left column's keys do nothing while the right one is focused
}

// updatePinnedMsg feeds non-key messages (spinner ticks) to the pinned list.
func (m *Model) updatePinnedMsg(msg tea.Msg) tea.Cmd {
	if _, isKey := msg.(tea.KeyPressMsg); isKey || m.pinned.URI == "" {
		return nil
	}
	return m.pinned.Update(msg)
}

// fullView is the whole screen minus the help line: browser left, pinned
// playlist right, now-playing bar under both. It is exactly w x h.
func (m *Model) fullView(w, h int) string {
	bodyH := max(3, h-1)
	lw, rw := fullscreen.Split(w)
	m.mediaPanel.SetWide(true)
	m.mediaPanel.SetSize(lw, bodyH)
	left := m.mediaPanel.View()

	title, body := "Pinned playlist", fullscreen.Hint(fullscreen.HintNoPin, rw-2, bodyH-2)
	if m.pinned.URI != "" {
		title, body = m.pinned.Name, m.pinned.View(rw, bodyH-1)
	}
	right := fullscreen.Column(mediapanel.Shell(rw, bodyH), title, body, rw, m.rightActive())
	return fullscreen.Compose(left, right, fullscreen.Bar(w, m.np))
}

// RightFocused is true while the pinned column has the keyboard.
func (m *Model) RightFocused() bool { return m.rightActive() }
