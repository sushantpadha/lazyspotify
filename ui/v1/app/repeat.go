package app

import (
	"context"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

// C2 repeat (ticket 03): r cycles off, context, track. Daemon state is the
// truth: it is read from /status once the player is ready and follows the
// repeat_context / repeat_track events, so changes made elsewhere show up too.
type repeatFeature struct {
	noFeature
	context, track bool
}

// repeatMode is 0 off, 1 context, 2 track (track wins when both are set).
func (r *repeatFeature) mode() int {
	switch {
	case r.track:
		return 2
	case r.context:
		return 1
	}
	return 0
}

func (m *Model) repeatMode() int {
	for _, f := range m.features {
		if r, ok := f.(*repeatFeature); ok {
			return r.mode()
		}
	}
	return 0
}

type repeatStatusMsg struct{ context, track bool }
type repeatDoneMsg struct{ context, track bool }
type repeatErrMsg struct{ err error }

var repeatNames = [...]string{"off", "all", "one"}

func (r *repeatFeature) key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if m.mediaCenter.IsOpen() || !key.Matches(msg, m.keys.Repeat) {
		return nil, false
	}
	if m.player == nil {
		return nil, true
	}
	p, next := m.player, (r.mode()+1)%3
	return func() tea.Msg {
		ctx := context.Background()
		var err error
		switch next {
		case 1:
			err = p.SetRepeatContext(ctx, true)
		case 2:
			err = p.SetRepeatTrack(ctx, true)
		default:
			if err = p.SetRepeatTrack(ctx, false); err == nil {
				err = p.SetRepeatContext(ctx, false)
			}
		}
		if err != nil {
			return repeatErrMsg{err}
		}
		return repeatDoneMsg{context: next >= 1, track: next == 2}
	}, true
}

func (r *repeatFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case repeatStatusMsg:
		r.context, r.track = msg.context, msg.track
	case repeatDoneMsg:
		r.context, r.track = msg.context, msg.track
		m.showNotice("Repeat: " + repeatNames[r.mode()])
	case repeatErrMsg:
		m.showNotice("Failed to set repeat: " + msg.err.Error())
	default:
		return nil, false
	}
	m.updatePlayerStatus()
	return nil, true
}

func (r *repeatFeature) ready(m *Model) tea.Cmd {
	p := m.player
	if p == nil {
		return nil
	}
	return func() tea.Msg {
		st, err := p.Status(context.Background())
		if err != nil || st == nil {
			return nil
		}
		return repeatStatusMsg{context: st.RepeatContext, track: st.RepeatTrack}
	}
}

func (r *repeatFeature) event(m *Model, ev models.PlayerEvent) tea.Cmd {
	if ev.Repeat == nil {
		return nil
	}
	switch ev.Type {
	case models.EventTypeRepeatContext:
		r.context = ev.Repeat.Value
	case models.EventTypeRepeatTrack:
		r.track = ev.Repeat.Value
	}
	m.updatePlayerStatus()
	return nil
}
