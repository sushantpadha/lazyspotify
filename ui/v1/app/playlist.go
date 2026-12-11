package app

import (
	"context"
	"fmt"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/overlay"
)

// C4 add to playlist (ticket 05): + opens the playlist picker overlay.

const (
	playlistOverlayID = "playlist"
	playlistTimeout   = 15 * time.Second
	// each contains lookup has its own timeout; a slow one must not hold up the rest.
	playlistContainsTimeout = 5 * time.Second
	playlistConcurrency     = 8
	// ponytail: one page of 500 playlists; page through if anyone has more.
	playlistLimit = 500
)

type playlistFeature struct {
	noFeature
	trackURI string
	seq      int // bumped per open; drops results of a closed picker
	rows     []overlay.Row
	sem      chan struct{} // bounds the in-flight contains calls of this picker
}

// playlistRow is the payload of a picker row: whether its contains lookup
// answered (checked) or failed.
type playlistRow struct{ checked, failed bool }

type playlistsLoadedMsg struct {
	seq  int
	rows []overlay.Row
	err  error
}

// playlistContainsMsg is one contains answer for the playlist uri.
type playlistContainsMsg struct {
	seq      int
	uri      string
	contains bool
	err      error
}

type playlistAddedMsg struct {
	name string
	err  error
}

func (f *playlistFeature) key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if !key.Matches(msg, m.keys.AddToPlaylist) {
		return nil, false
	}
	t, ok := m.target()
	if !ok || !t.IsTrack() {
		m.showNotice("Select a track to add")
		return nil, true
	}
	f.trackURI = t.Entity.ID
	f.seq++
	f.rows = nil
	f.sem = make(chan struct{}, playlistConcurrency)
	m.openOverlay(overlay.New(overlay.Config{
		ID: playlistOverlayID, Title: "Add to playlist", Filter: true,
		Empty: "Loading playlists…", Hint: "enter add  esc close",
	}))
	return loadPlaylistsCmd(m, f.seq), true
}

func loadPlaylistsCmd(m *Model, seq int) tea.Cmd {
	p := m.player
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), playlistTimeout)
		defer cancel()
		res, err := p.Playlists(ctx, 0, playlistLimit)
		if err != nil {
			return playlistsLoadedMsg{seq: seq, err: err}
		}
		rows := make([]overlay.Row, 0, len(res.Items))
		for _, pl := range res.Items {
			if pl.CanEdit { // owned or collaborative, as the daemon judges it
				rows = append(rows, overlay.Row{ID: pl.URI, Label: pl.Name, Data: playlistRow{}})
			}
		}
		return playlistsLoadedMsg{seq: seq, rows: rows}
	}
}

// containsCmd looks up one playlist with its own timeout, at most
// playlistConcurrency at a time (the timeout starts once a slot is free).
func (f *playlistFeature) containsCmd(m *Model, uri string) tea.Cmd {
	p, track, seq, sem := m.player, f.trackURI, f.seq, f.sem
	return func() tea.Msg {
		sem <- struct{}{}
		defer func() { <-sem }()
		ctx, cancel := context.WithTimeout(context.Background(), playlistContainsTimeout)
		defer cancel()
		has, err := p.PlaylistContains(ctx, uri, []string{track})
		return playlistContainsMsg{seq: seq, uri: uri, contains: has[track], err: err}
	}
}

func (f *playlistFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case playlistsLoadedMsg:
		if msg.seq != f.seq || !m.overlayOpen(playlistOverlayID) {
			return nil, true
		}
		if msg.err != nil {
			m.closeOverlay()
			m.showActionError("Load playlists", msg.err)
			return nil, true
		}
		if len(msg.rows) == 0 {
			m.overlay.SetEmpty("No editable playlists")
		}
		f.rows = msg.rows
		m.overlay.SetSections(overlay.Section{Rows: f.rows})
		cmds := make([]tea.Cmd, len(f.rows))
		for i, r := range f.rows {
			cmds[i] = f.containsCmd(m, r.ID)
		}
		return tea.Batch(cmds...), true
	case playlistContainsMsg:
		if msg.seq != f.seq {
			return nil, true
		}
		for i := range f.rows {
			if f.rows[i].ID != msg.uri {
				continue
			}
			f.rows[i].Data = playlistRow{checked: msg.err == nil, failed: msg.err != nil}
			if msg.contains {
				f.rows[i].Mark = overlay.MarkContains
			}
		}
		if m.overlayOpen(playlistOverlayID) {
			m.overlay.SetSections(overlay.Section{Rows: f.rows})
		}
	case playlistAddedMsg:
		if msg.err != nil {
			m.showActionError("Add to playlist", msg.err)
		} else {
			m.showNotice("Added to " + msg.name)
		}
	case overlay.SelectMsg:
		if msg.Overlay != playlistOverlayID {
			return nil, false
		}
		if st, _ := msg.Row.Data.(playlistRow); !st.checked {
			// the lookup failed or has not answered yet
			m.overlay.Ask(fmt.Sprintf("Couldn't check %s, add anyway?", msg.Row.Label), msg.Row)
			return nil, true
		}
		if msg.Row.Mark == overlay.MarkContains {
			m.overlay.Ask(fmt.Sprintf("Already in %s, add again?", msg.Row.Label), msg.Row)
			return nil, true
		}
		return f.add(m, msg.Row), true
	case overlay.ConfirmMsg:
		if msg.Overlay != playlistOverlayID {
			return nil, false
		}
		if msg.Yes {
			return f.add(m, msg.Row), true
		}
		return nil, true
	default:
		return nil, false
	}
	return nil, true
}

func (f *playlistFeature) add(m *Model, row overlay.Row) tea.Cmd {
	m.closeOverlay()
	p, track := m.player, f.trackURI
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), playlistTimeout)
		defer cancel()
		return playlistAddedMsg{row.Label, p.PlaylistAddTracks(ctx, row.ID, []string{track})}
	}
}
