package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/core/player"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/overlay"
)

// C1 queue (ticket 07): a adds to the queue, Q opens the queue overlay.

const (
	queueOverlayID  = "queue"
	queueListLimit  = 20  // context tracks asked for; the daemon lists at most 32 in all
	queueAddCap     = 100 // tracks an album or playlist `a` enqueues
	queueAddTimeout = 60 * time.Second
	queueStaleText  = "Queue changed, try again"
	// queueNothingPlaying is shown when `a` has no playing context to queue into.
	queueNothingPlaying = "Play something first"
	queueActionTimeout  = 10 * time.Second
)

type queueFeature struct {
	noFeature
	seq        int    // latest GET /player/queue request; older answers are dropped
	adding     bool   // an album or playlist is being enqueued
	acting     bool   // an enter (skip_to) or x (remove) is in flight; further ones are ignored
	contextURI string // playing context, from the last metadata event
	album      string
}

// queueAddedMsg is the outcome of `a`: queued of total tracks reached the queue.
type queueAddedMsg struct {
	name          string
	queued, total int
	batch         bool // an album or playlist (adding was set)
	noContext     bool // the daemon answered 400: nothing is playing
}

// queueListMsg is a GET /player/queue answer; open says it should open the overlay.
type queueListMsg struct {
	seq  int
	open bool
	resp *models.QueueResponse
	err  error
}

// queueActionMsg is the outcome of enter (skip_to) or x (remove).
type queueActionMsg struct {
	what string // for the failure notice
	err  error
}

// queueRow is the payload of an overlay row.
type queueRow struct {
	Index    int
	URI      string
	Provider string
}

func (f *queueFeature) key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	switch {
	case key.Matches(msg, m.keys.OpenQueue):
		return f.fetch(m, true), true
	case key.Matches(msg, m.keys.AddToQueue):
		if !m.mediaCenter.IsOpen() {
			return nil, false
		}
		t, ok := m.target()
		if !ok {
			return nil, true
		}
		if m.songInfo.URI == "" {
			m.showNotice(queueNothingPlaying)
			return nil, true
		}
		return f.add(m, t), true
	}
	return nil, false
}

func (f *queueFeature) add(m *Model, t target) tea.Cmd {
	switch t.Kind {
	case common.Artists:
		m.showNotice("Can't queue an artist")
		return nil
	case common.Tracks:
		return func() tea.Msg { return queueAdded(m, t.Entity.Name, []string{t.Entity.ID}, false) }
	}
	if f.adding {
		m.showNotice("Still queueing, wait a moment")
		return nil
	}
	f.adding = true
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), queueAddTimeout)
		defer cancel()
		uris, err := resolveContextTracks(ctx, m, t.Kind, t.Entity.ID, queueAddCap)
		if err != nil || len(uris) == 0 {
			return queueAddedMsg{name: t.Entity.Name, total: max(len(uris), 1), batch: true}
		}
		return queueAdded(m, t.Entity.Name, uris, true)
	}
}

// queueAdded enqueues uris in order and stops at the first failure.
func queueAdded(m *Model, name string, uris []string, batch bool) queueAddedMsg {
	out := queueAddedMsg{name: name, total: len(uris), batch: batch}
	if m.player == nil {
		return out
	}
	for _, uri := range uris {
		if err := m.player.AddToQueue(context.Background(), uri); err != nil {
			var se *player.StatusError
			out.noContext = errors.As(err, &se) && se.Code == http.StatusBadRequest
			break
		}
		out.queued++
	}
	return out
}

// resolveContextTracks lists the track URIs of an album or playlist in play
// order, the way the media panel does: albums through the Web API, playlists
// through the daemon's resolver.
func resolveContextTracks(ctx context.Context, m *Model, kind common.ListKind, uri string, limit int) ([]string, error) {
	var uris []string
	for offset := 0; len(uris) < limit; {
		var page []string
		more := false
		switch {
		case kind == common.Albums && m.spotifyClient != nil:
			p, err := m.spotifyClient.GetAlbumTracks(ctx, uri, offset)
			if err != nil {
				return uris, err
			}
			for _, t := range p.Tracks {
				page = append(page, string(t.URI))
			}
			offset += len(p.Tracks)
			more = len(p.Tracks) > 0 && offset < int(p.Total)
		case kind == common.Playlists && m.player != nil:
			p, err := m.player.GetPlaylistTracks(ctx, uri, offset, 50)
			if err != nil {
				return uris, err
			}
			for _, t := range p.Tracks {
				page = append(page, t.URI)
			}
			offset += len(p.Tracks)
			more = p.HasNext && len(p.Tracks) > 0
		default:
			return uris, errors.New("no client to resolve tracks")
		}
		for _, u := range page {
			if u != "" && len(uris) < limit {
				uris = append(uris, u)
			}
		}
		if !more {
			break
		}
	}
	return uris, nil
}

func (f *queueFeature) fetch(m *Model, open bool) tea.Cmd {
	if m.player == nil {
		m.showNotice("Player not ready")
		return nil
	}
	f.seq++
	seq := f.seq
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		resp, err := m.player.Queue(ctx, queueListLimit)
		return queueListMsg{seq: seq, open: open, resp: resp, err: err}
	}
}

func (f *queueFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case queueAddedMsg:
		f.adding = f.adding && !msg.batch
		switch {
		case msg.queued == 0 && msg.noContext:
			m.showNotice(queueNothingPlaying)
		case msg.queued == 0:
			m.showNotice("Couldn't queue " + msg.name)
		case msg.queued < msg.total:
			m.showNotice(fmt.Sprintf("Queued %d of %d", msg.queued, msg.total))
		case msg.batch && msg.total > 1:
			m.showNotice(fmt.Sprintf("Queued: %s (%d tracks)", msg.name, msg.total))
		default:
			m.showNotice("Queued: " + msg.name)
		}
		if m.overlayOpen(queueOverlayID) {
			return f.fetch(m, false), true
		}
		return nil, true
	case queueListMsg:
		f.listed(m, msg)
		return nil, true
	case queueActionMsg:
		f.acting = false
		if msg.err != nil {
			var se *player.StatusError
			if errors.As(msg.err, &se) && se.Code == http.StatusConflict {
				m.showNotice(queueStaleText)
			} else {
				m.showNotice("Couldn't " + msg.what)
			}
		}
		if m.overlayOpen(queueOverlayID) {
			return f.fetch(m, false), true
		}
		return nil, true
	case overlay.SelectMsg:
		if msg.Overlay != queueOverlayID {
			return nil, false
		}
		if f.acting {
			return nil, true
		}
		r := msg.Row.Data.(queueRow)
		f.acting = true
		return queueAction("skip to that track", func(ctx context.Context) error { return m.player.SkipTo(ctx, r.Index, r.URI) }), true
	case overlay.RemoveMsg:
		if msg.Overlay != queueOverlayID {
			return nil, false
		}
		r := msg.Row.Data.(queueRow)
		if r.Provider != models.QueueProviderQueue {
			return nil, true // context rows are not removable
		}
		if f.acting {
			return nil, true
		}
		f.acting = true
		return queueAction("remove that track", func(ctx context.Context) error { return m.player.RemoveFromQueue(ctx, r.Index, r.URI) }), true
	}
	return nil, false
}

func queueAction(what string, call func(context.Context) error) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), queueActionTimeout)
		defer cancel()
		return queueActionMsg{what: what, err: call(ctx)}
	}
}

// listed shows an answer to GET /player/queue: it opens the overlay or
// refreshes the open one. Stale answers are dropped.
func (f *queueFeature) listed(m *Model, msg queueListMsg) {
	if msg.seq != f.seq {
		return
	}
	if msg.err != nil {
		if msg.open {
			m.showNotice("Couldn't load the queue")
		}
		return
	}
	sections := f.sections(m, msg.resp.Tracks)
	switch {
	case m.overlayOpen(queueOverlayID):
		m.overlay.SetSections(sections...)
	case msg.open && m.overlay == nil:
		m.openOverlay(overlay.New(overlay.Config{
			ID: queueOverlayID, Title: "Queue", Empty: "Nothing queued",
			Hint: "enter jump  x remove  esc close", CloseKeys: []string{"Q"},
		}, sections...))
	}
}

func (f *queueFeature) sections(m *Model, tracks []models.QueueTrack) []overlay.Section {
	var queued, ctx []overlay.Row
	for i, t := range tracks {
		label := t.Name
		if label == "" {
			label = "Unknown track"
		}
		if len(t.Artists) > 0 {
			label += " — " + strings.Join(t.Artists, ", ")
		}
		// The index is part of the ID so the same track queued twice has two rows.
		row := overlay.Row{ID: fmt.Sprintf("%d:%s", i, t.URI), Label: label, Data: queueRow{Index: i, URI: t.URI, Provider: t.Provider}}
		if t.Provider == models.QueueProviderQueue {
			row.Label = "+ " + row.Label
			queued = append(queued, row)
		} else {
			ctx = append(ctx, row)
		}
	}
	var out []overlay.Section
	if len(queued) > 0 {
		out = append(out, overlay.Section{Header: "Queued", Rows: queued})
	}
	if len(ctx) > 0 {
		header := "Up next from context"
		if name := f.contextName(m); name != "" {
			header = "Up next from " + name
		}
		out = append(out, overlay.Section{Header: header, Divider: true, Rows: ctx})
	}
	return out
}

func (f *queueFeature) contextName(m *Model) string {
	if f.contextURI == "" || m.history == nil || !models.IsReplayableContext(f.contextURI) {
		return ""
	}
	return m.history.ContextName(f.contextURI, f.album)
}

func (f *queueFeature) event(m *Model, ev models.PlayerEvent) tea.Cmd {
	if ev.Type != models.EventTypeMetadata || ev.Metadata == nil {
		return nil
	}
	f.contextURI, f.album = ev.Metadata.ContextURI, ev.Metadata.AlbumName
	if m.overlayOpen(queueOverlayID) {
		return f.fetch(m, false)
	}
	return nil
}
