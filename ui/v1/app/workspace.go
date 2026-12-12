package app

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/overlay"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/workspace"
)

// F03 full screen: P cycles the panel, t pins a playlist, + adds to the pin.
// The panel state and the pin are saved through core/state (ui/v1/workspace).

const (
	pinAddOverlayID = "pinadd"
	pinnedLimit     = 100 // ponytail: first 100 tracks of the pin; page through if anyone wants more
)

func (m *Model) restoreWorkspace() {
	s := workspace.Load()
	m.mediaCenter.SetMode(s.Mode)
	if s.PinURI != "" {
		m.mediaCenter.Pin(s.PinURI, s.PinName)
	}
	m.wsSaved = workspace.Saved{Mode: s.Mode, PinURI: s.PinURI, PinName: s.PinName}
}

// saveWorkspace writes the panel state and pin when they changed.
func (m *Model) saveWorkspace() {
	uri, name := m.mediaCenter.Pinned()
	cur := workspace.Saved{Mode: m.mediaCenter.Mode(), PinURI: uri, PinName: name}
	if cur == m.wsSaved {
		return
	}
	m.wsSaved = cur
	if err := workspace.Save(cur); err != nil {
		logger.Log.Warn().Err(err).Msg("saving panel state failed")
	}
}

// fullScreenHelpRows is how many rows the help line takes from the full-screen view.
func (m *Model) fullScreenHelpRows(helpLine string) int {
	if !m.mediaCenter.Full() {
		return 0
	}
	return lipgloss.Height(helpLine)
}

// handlePanelTransport lets playback keys work with the browser open. The
// keys the browser needs itself (h/j/k/l, arrows, brackets, ctrl+u/d) stay its own.
func (m *Model) handlePanelTransport(msg tea.Msg, centerCmd tea.Cmd, typing bool) (tea.Cmd, bool) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok || typing {
		return nil, false
	}
	switch k.String() {
	case "h", "j", "k", "l", "left", "right", "[", "]", "ctrl+u", "ctrl+d":
		return nil, false
	}
	return m.handleTransportInput(msg, centerCmd)
}

type pinFeature struct{ noFeature }

type pinCheckedMsg struct {
	uri, name string
	canEdit   bool
	err       error
}

type pinnedLoadedMsg struct {
	uri      string
	entities []common.Entity
	err      error
}

// pinAddCheckedMsg is the answer of the duplicate check before an add.
type pinAddCheckedMsg struct {
	uris     []string
	loadErr  error // the album's tracks could not be listed
	checkErr error // the contains lookup failed
	has      bool
}

type pinAddedMsg struct {
	name string
	err  error
}

func (f *pinFeature) key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	switch {
	case key.Matches(msg, m.keys.Pin) && m.mediaCenter.IsOpen():
		t, ok := m.target()
		if !ok || t.Kind != common.Playlists {
			m.showNotice("Select a playlist to pin")
			return nil, true
		}
		return f.lookup(m, t.Entity.ID, t.Entity.Name), true
	case key.Matches(msg, m.keys.AddToPlaylist):
		uri, _ := m.mediaCenter.Pinned()
		t, ok := m.target()
		if uri == "" || !m.mediaCenter.Full() || m.mediaCenter.RightFocused() || !ok || (t.Kind != common.Tracks && t.Kind != common.Albums) {
			return nil, false // the picker handles it
		}
		return f.check(m, t, uri), true
	}
	return nil, false
}

// lookup asks the daemon whether the playlist is editable before pinning it.
func (f *pinFeature) lookup(m *Model, uri, name string) tea.Cmd {
	p := m.player
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), playlistTimeout)
		defer cancel()
		res, err := p.Playlists(ctx, 0, playlistLimit)
		if err != nil {
			return pinCheckedMsg{err: err}
		}
		for _, pl := range res.Items {
			if pl.URI == uri {
				return pinCheckedMsg{uri: uri, name: name, canEdit: pl.CanEdit}
			}
		}
		return pinCheckedMsg{uri: uri, name: name}
	}
}

func loadPinnedCmd(m *Model, uri string) tea.Cmd {
	p := m.player
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), playlistTimeout)
		defer cancel()
		res, err := p.GetPlaylistTracks(ctx, uri, 0, pinnedLimit)
		if err != nil {
			return pinnedLoadedMsg{uri: uri, err: err}
		}
		return pinnedLoadedMsg{uri: uri, entities: adaptResolvedPlaylistTracks(res.Tracks)}
	}
}

// check lists the URIs to add (an album's tracks, one page) and asks the
// daemon which of them the pin already holds.
func (f *pinFeature) check(m *Model, t target, uri string) tea.Cmd {
	p, web := m.player, m.spotifyClient
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), playlistTimeout)
		defer cancel()
		uris := []string{t.Entity.ID}
		if t.Kind == common.Albums {
			if web == nil {
				return pinAddCheckedMsg{loadErr: fmt.Errorf("no Web API client")}
			}
			page, err := web.GetAlbumTracks(ctx, t.Entity.ID, 0)
			if err != nil {
				return pinAddCheckedMsg{loadErr: err}
			}
			uris = uris[:0]
			for _, tr := range page.Tracks {
				uris = append(uris, string(tr.URI))
			}
			if len(uris) == 0 {
				return pinAddCheckedMsg{loadErr: fmt.Errorf("album has no tracks")}
			}
		}
		has, err := p.PlaylistContains(ctx, uri, uris)
		if err != nil {
			return pinAddCheckedMsg{uris: uris, checkErr: err}
		}
		for _, h := range has {
			if h {
				return pinAddCheckedMsg{uris: uris, has: true}
			}
		}
		return pinAddCheckedMsg{uris: uris}
	}
}

func (f *pinFeature) add(m *Model, uris []string) tea.Cmd {
	p := m.player
	uri, name := m.mediaCenter.Pinned()
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), playlistTimeout)
		defer cancel()
		return pinAddedMsg{name: name, err: p.PlaylistAddTracks(ctx, uri, uris)}
	}
}

func (f *pinFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case pinCheckedMsg:
		switch {
		case msg.err != nil:
			m.showActionError("Pin playlist", msg.err)
		case !msg.canEdit:
			m.showNotice("Can't edit " + msg.name)
		default:
			m.showNotice("Pinned " + msg.name)
			return tea.Batch(m.mediaCenter.Pin(msg.uri, msg.name), loadPinnedCmd(m, msg.uri)), true
		}
	case pinnedLoadedMsg:
		if uri, _ := m.mediaCenter.Pinned(); msg.uri != uri {
			return nil, true // an old pin's answer
		}
		if msg.err != nil {
			m.showActionError("Load pinned playlist", msg.err)
			return nil, true
		}
		return m.mediaCenter.SetPinnedContent(msg.entities), true
	case pinAddCheckedMsg:
		_, name := m.mediaCenter.Pinned()
		row := overlay.Row{ID: pinAddOverlayID, Label: name, Data: msg.uris}
		switch {
		case msg.loadErr != nil:
			m.showActionError("Add to playlist", msg.loadErr)
		case msg.has:
			f.ask(m, fmt.Sprintf("Already in %s, add again?", name), row)
		case msg.checkErr != nil:
			f.ask(m, fmt.Sprintf("Couldn't check %s, add anyway?", name), row)
		default:
			return f.add(m, msg.uris), true
		}
	case pinAddedMsg:
		if msg.err != nil {
			m.showActionError("Add to playlist", msg.err)
			return nil, true
		}
		m.showNotice("Added to " + msg.name)
		uri, _ := m.mediaCenter.Pinned()
		return loadPinnedCmd(m, uri), true
	case overlay.ConfirmMsg:
		if msg.Overlay != pinAddOverlayID {
			return nil, false
		}
		m.closeOverlay()
		if uris, _ := msg.Row.Data.([]string); msg.Yes {
			return f.add(m, uris), true
		}
	default:
		return nil, false
	}
	return nil, true
}

func (f *pinFeature) ask(m *Model, prompt string, row overlay.Row) {
	m.openOverlay(overlay.New(overlay.Config{ID: pinAddOverlayID, Title: "Add to " + strings.TrimSpace(row.Label)}))
	m.overlay.Ask(prompt, row)
}

// ready reloads the pin that was restored from disk.
func (f *pinFeature) ready(m *Model) tea.Cmd {
	if uri, _ := m.mediaCenter.Pinned(); uri != "" {
		return loadPinnedCmd(m, uri)
	}
	return nil
}
