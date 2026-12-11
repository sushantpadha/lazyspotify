package app

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

const (
	plMine   = "spotify:playlist:mine"
	plCollab = "spotify:playlist:collab"
	plLocked = "spotify:playlist:locked"
)

func playlistHarness(t *testing.T) *harness {
	h := newHarness(t, 120, 40)
	h.daemon.SetPlaylists([]models.LibraryPlaylist{
		{URI: plMine, Name: "Road Trip", CanEdit: true},
		{URI: plCollab, Name: "Party Mix", Collaborative: true, CanEdit: true},
		{URI: plLocked, Name: "Spotify Hits", OwnerUsername: "spotify"},
	})
	h.daemon.SetPlaylistTracks(plCollab, "spotify:track:test")
	h.Emit(testSongEvent())
	h.daemon.Reset()
	return h
}

func TestPlaylistPickerListsEditableWithMarks(t *testing.T) {
	h := playlistHarness(t)
	h.Key("+")
	v := h.View()
	if !strings.Contains(v, "Road Trip") || !strings.Contains(v, "Party Mix") || strings.Contains(v, "Spotify Hits") {
		t.Fatalf("rows wrong:\n%s", v)
	}
	assertGolden(t, "playlist_picker_120x40", v)
}

func TestPlaylistPickerFilters(t *testing.T) {
	h := playlistHarness(t)
	h.Key("+")
	h.Key("p")
	h.Key("a")
	h.Key("r")
	v := h.View()
	if strings.Contains(v, "Road Trip") || !strings.Contains(v, "Party Mix") {
		t.Fatalf("filter did not narrow:\n%s", v)
	}
}

func TestPlaylistAddSendsTrackAndNotices(t *testing.T) {
	h := playlistHarness(t)
	h.Key("+")
	h.Key("enter")
	if got := h.daemon.PlaylistTracks(plMine); !slices.Equal(got, []string{"spotify:track:test"}) {
		t.Fatalf("playlist tracks = %v", got)
	}
	if h.m.overlay != nil {
		t.Fatal("overlay still open")
	}
	if v := h.View(); !strings.Contains(v, "Added to Road Trip") {
		t.Fatalf("no notice:\n%s", v)
	}
}

func TestPlaylistDuplicateAsksFirst(t *testing.T) {
	h := playlistHarness(t)
	h.Key("+")
	h.Key("down")
	h.Key("enter")
	if v := h.View(); !strings.Contains(v, "Already in Party Mix, add again? y/n") {
		t.Fatalf("no confirm:\n%s", v)
	}
	if n := len(h.daemon.PlaylistTracks(plCollab)); n != 1 {
		t.Fatalf("added before confirm: %d", n)
	}
	h.Key("n")
	if n := len(h.daemon.PlaylistTracks(plCollab)); n != 1 {
		t.Fatalf("n added anyway: %d", n)
	}
	h.Key("enter")
	h.Key("y")
	if n := len(h.daemon.PlaylistTracks(plCollab)); n != 2 {
		t.Fatalf("y did not add: %d", n)
	}
}

func TestPlaylistNonTrackShowsNotice(t *testing.T) {
	h := playlistHarness(t)
	h.Key("P")
	h.Key("+")
	if h.m.overlay != nil {
		t.Fatal("overlay opened for a playlist row")
	}
	if v := h.View(); !strings.Contains(v, "Select a track to add") {
		t.Fatalf("no notice:\n%s", v)
	}
}

// Rows show as soon as the list arrives; the marks fill in as lookups answer.
func TestPlaylistRowsShowBeforeMarks(t *testing.T) {
	h := playlistHarness(t)
	_, cmd := h.m.Update(tea.KeyPressMsg{Code: '+', Text: "+"})
	msg := cmd() // the playlist list
	_, lookups := h.m.Update(msg)
	v := h.View()
	if !strings.Contains(v, "Party Mix") || strings.Contains(v, "✓") {
		t.Fatalf("want rows without marks yet:\n%s", v)
	}
	h.run(lookups)
	if v := h.View(); !strings.Contains(v, "✓ Party Mix") {
		t.Fatalf("mark did not arrive:\n%s", v)
	}
}

func TestPlaylistUncheckedRowAsksBeforeAdding(t *testing.T) {
	h := playlistHarness(t)
	h.daemon.SetStatus("/library/playlists/contains", 500)
	h.Key("+")
	h.Key("enter")
	if v := h.View(); !strings.Contains(v, "Couldn't check Road Trip, add anyway? y/n") {
		t.Fatalf("no confirm:\n%s", v)
	}
	if n := len(h.daemon.PlaylistTracks(plMine)); n != 0 {
		t.Fatalf("added before confirm: %d", n)
	}
	h.Key("y")
	if got := h.daemon.PlaylistTracks(plMine); !slices.Equal(got, []string{"spotify:track:test"}) {
		t.Fatalf("playlist tracks = %v", got)
	}
}
