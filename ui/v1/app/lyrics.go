package app

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	corelyrics "github.com/dubeyKartikay/lazyspotify/core/lyrics"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

// newLyricsProvider builds the configured lyrics source. Tests replace it so
// nothing reaches the network.
var newLyricsProvider = func() corelyrics.Provider {
	return corelyrics.ByName(utils.GetConfig().Lyrics.Provider)
}

// lyricsOnEvent starts a lyrics fetch for the track a metadata event announces.
func (m *Model) lyricsOnEvent(ev models.PlayerEvent) tea.Cmd {
	md := ev.Metadata
	if ev.Type != models.EventTypeMetadata || md == nil {
		return nil
	}
	q := corelyrics.Query{URI: md.URI, Title: md.Name, Album: md.AlbumName, DurationSec: md.Duration / 1000}
	if len(md.ArtistNames) > 0 {
		q.Artist = md.ArtistNames[0]
	}
	return m.lyrics.OnMetadata(q)
}

// lyricsLayer places the pane in the free rows under the player, above the
// visualizer strip and the help line. It returns nil when there is no room.
func (m *Model) lyricsLayer(mediaCenterView string, reservedRows int) *lipgloss.Layer {
	mediaH := lipgloss.Height(mediaCenterView)
	top := (m.height - mediaH) / 2
	free := top - reservedRows // top is also the floor of the bottom margin
	pane := m.lyrics.View(min(m.width, lipgloss.Width(mediaCenterView)), free, m.songInfo.Position)
	if pane == "" {
		return nil
	}
	x := (m.width - lipgloss.Width(pane)) / 2
	return lipgloss.NewLayer(pane).X(x).Y(top + mediaH).ID("lyrics")
}
