package app

import (
	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/overlay"
)

// Lane C features (repeat, like, add to playlist, output, queue) each live in
// their own file and plug in through this interface, so update.go stays thin
// wiring and tickets don't touch the same files. A feature embeds noFeature
// and overrides only the hooks it needs; its state lives in its own struct.
//
// To add behaviour, edit your feature's file (repeat.go, like.go, playlist.go,
// output.go, queue.go). Helpers available to every hook: m.target(),
// m.showNotice, m.openOverlay/closeOverlay/overlayOpen, m.player.
type feature interface {
	// key sees every key press that reaches the app's transport layer while
	// no text input or overlay owns the keyboard. Check m.mediaCenter.IsOpen()
	// for panel-scoped keys. Return true when the key was yours.
	key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool)
	// msg sees every other message: your own async result msgs and the
	// overlay msgs (overlay.SelectMsg, RemoveMsg, ConfirmMsg, CloseMsg; check
	// the Overlay id). Return true when the message was yours.
	msg(m *Model, msg tea.Msg) (tea.Cmd, bool)
	// ready runs once the player is ready (e.g. read /status, re-apply a saved output).
	ready(m *Model) tea.Cmd
	// event runs for every player event, after the app applied it:
	// m.songInfo already holds the new track on a metadata event.
	event(m *Model, ev models.PlayerEvent) tea.Cmd
}

// noFeature is the do-nothing base of every feature.
type noFeature struct{}

func (noFeature) key(*Model, tea.KeyPressMsg) (tea.Cmd, bool) { return nil, false }
func (noFeature) msg(*Model, tea.Msg) (tea.Cmd, bool)         { return nil, false }
func (noFeature) ready(*Model) tea.Cmd                        { return nil }
func (noFeature) event(*Model, models.PlayerEvent) tea.Cmd    { return nil }

func newFeatures() []feature {
	return []feature{&repeatFeature{}, &likeFeature{}, &pinFeature{}, &playlistFeature{}, &outputFeature{}, &queueFeature{}, &settingsFeature{}, &cacheFeature{}}
}

func (m *Model) handleFeatureKey(msg tea.Msg, typing bool) (tea.Cmd, bool) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok || typing {
		return nil, false
	}
	for _, f := range m.features {
		if cmd, handled := f.key(m, k); handled {
			return cmd, true
		}
	}
	return nil, false
}

// handleFeatureMsg also drops the overlay on overlay.CloseMsg, then lets the
// features react to it too (e.g. to stop refreshing).
func (m *Model) handleFeatureMsg(msg tea.Msg) (tea.Cmd, bool) {
	closed, isClose := msg.(overlay.CloseMsg)
	if isClose && m.overlayOpen(closed.Overlay) {
		m.closeOverlay()
	}
	var cmds []tea.Cmd
	handled := isClose
	for _, f := range m.features {
		if cmd, ok := f.msg(m, msg); ok {
			cmds = append(cmds, cmd)
			handled = true
		}
	}
	return tea.Batch(cmds...), handled
}

func (m *Model) featuresReady() tea.Cmd {
	var cmds []tea.Cmd
	for _, f := range m.features {
		cmds = append(cmds, f.ready(m))
	}
	return tea.Batch(cmds...)
}

func (m *Model) featuresEvent(ev models.PlayerEvent) tea.Cmd {
	var cmds []tea.Cmd
	for _, f := range m.features {
		cmds = append(cmds, f.event(m, ev))
	}
	return tea.Batch(cmds...)
}
