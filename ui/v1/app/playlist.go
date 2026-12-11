package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/overlay"
)

// C4 add to playlist (ticket 05): + opens the playlist picker overlay.

const (
	playlistOverlayID = "playlist"
	playlistTimeout   = 15 * time.Second
	// ponytail: one page of 500 playlists; page through if anyone has more.
	playlistLimit = 500
)

type playlistFeature struct {
	noFeature
	trackURI string
	seq      int // bumped per open; drops results of a closed picker
}

type playlistsLoadedMsg struct {
	seq      int
	sections []overlay.Section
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
	m.openOverlay(overlay.New(overlay.Config{
		ID: playlistOverlayID, Title: "Add to playlist", Filter: true,
		Empty: "Loading playlists…", Hint: "enter add  esc close",
	}))
	return loadPlaylistsCmd(m, f.seq, f.trackURI), true
}

func loadPlaylistsCmd(m *Model, seq int, track string) tea.Cmd {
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
				rows = append(rows, overlay.Row{ID: pl.URI, Label: pl.Name})
			}
		}
		// ✓ marks: one contains call per playlist, a few at a time.
		var wg sync.WaitGroup
		sem := make(chan struct{}, 8)
		for i := range rows {
			wg.Add(1)
			sem <- struct{}{}
			go func() {
				defer wg.Done()
				defer func() { <-sem }()
				if has, err := p.PlaylistContains(ctx, rows[i].ID, []string{track}); err == nil && has[track] {
					rows[i].Mark = overlay.MarkContains
				}
			}()
		}
		wg.Wait()
		return playlistsLoadedMsg{seq: seq, sections: []overlay.Section{{Rows: rows}}}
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
		if len(msg.sections[0].Rows) == 0 {
			m.overlay.SetEmpty("No editable playlists")
		}
		m.overlay.SetSections(msg.sections...)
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
