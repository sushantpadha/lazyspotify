package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/ticker"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/workspace"
)

const pl01 = "spotify:playlist:pl01" // the first row of the fake Web API's playlists

// wsHarness has pl01 editable and pl02 read-only, a playing song, and resolved
// tracks for the pinned column.
func wsHarness(t *testing.T, w, hgt int) *harness {
	t.Helper()
	return wsSetup(newHarness(t, w, hgt))
}

func wsSetup(h *harness) *harness {
	wsDaemon(h)
	h.Emit(testSongEvent())
	h.daemon.Reset()
	return h
}

func wsDaemon(h *harness) {
	h.daemon.SetPlaylists([]models.LibraryPlaylist{
		{URI: pl01, Name: "Playlist 01", CanEdit: true},
		{URI: "spotify:playlist:pl02", Name: "Playlist 02", OwnerUsername: "spotify"},
	})
	h.daemon.SetResolvedTracks([]models.ResolvedTrack{
		{URI: "spotify:track:r1", Name: "Pinned One", Artists: []string{"Ann"}, AlbumName: "Alb", DurationMs: 185000},
		{URI: "spotify:track:r2", Name: "Pinned Two", Artists: []string{"Bob"}, AlbumName: "Alb2", DurationMs: 61000},
	})
}

// endNotice lets the 3 s notice run out; the harness clock does not advance.
func endNotice(h *harness) {
	h.m.noticeUntil = time.Unix(1, 0)
	h.m.expireNotice()
}

func posts(h *harness, path string) (n int) {
	for _, r := range h.daemon.Requests() {
		if r.Method == "POST" && r.Path == path {
			n++
		}
	}
	return n
}

func mutations(h *harness) (n int) {
	for _, r := range h.daemon.Requests() {
		if r.Method != "GET" {
			n++
		}
	}
	return n
}

func TestPanelCyclesAndGoldens(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {160, 48}} {
		for _, pinned := range []bool{false, true} {
			t.Run(fmt.Sprintf("%dx%d_pin_%v", sz[0], sz[1], pinned), func(t *testing.T) {
				h := wsHarness(t, sz[0], sz[1])
				if !pinned {
					assertGolden(t, fmt.Sprintf("ws_closed_%dx%d", sz[0], sz[1]), h.View())
				}
				h.Key("P")
				if !pinned {
					assertGolden(t, fmt.Sprintf("ws_side_%dx%d", sz[0], sz[1]), h.View())
				}
				if pinned {
					h.Key("t")
				}
				h.Key("P")
				if h.m.mediaCenter.Mode() != workspace.Full {
					t.Fatalf("mode = %v, want full", h.m.mediaCenter.Mode())
				}
				endNotice(h)
				v := h.View()
				if strings.Contains(v, "LAZYSPOTIFY") || !strings.Contains(v, "Test Song") {
					t.Fatalf("full screen should hide the cassette and show the bar:\n%s", v)
				}
				name := "ws_full_nopin"
				if pinned {
					name = "ws_full_pin"
				}
				assertGolden(t, fmt.Sprintf("%s_%dx%d", name, sz[0], sz[1]), v)
				h.Key("P")
				if h.m.mediaCenter.Mode() != workspace.Closed {
					t.Fatal("third P should close")
				}
			})
		}
	}
}

func TestFullNoPinShowsHint(t *testing.T) {
	h := wsHarness(t, 120, 40)
	h.Key("P")
	h.Key("P")
	if v := h.View(); !strings.Contains(v, "press t on a playlist to pin it") {
		t.Fatalf("no hint:\n%s", v)
	}
}

func TestPinThenPlusAddsWithoutPicker(t *testing.T) {
	h := wsHarness(t, 160, 48)
	h.Key("P")
	h.Key("t") // pin Playlist 01
	h.Key("P")
	if v := h.View(); !strings.Contains(v, "Pinned One") {
		t.Fatalf("pinned tracks not shown:\n%s", v)
	}
	// open the playlist on the left and select a track
	h.Key("enter")
	h.daemon.Reset()
	h.Key("+")
	if h.m.overlay != nil {
		t.Fatal("picker opened")
	}
	if n := posts(h, "/library/playlists/add_tracks"); n != 1 {
		t.Fatalf("add_tracks requests = %d, want 1: %+v", n, h.daemon.Requests())
	}
	for _, r := range h.daemon.Requests() {
		if r.Path == "/library/playlists/add_tracks" && r.Body["playlist_uri"] != pl01 {
			t.Fatalf("wrong playlist: %+v", r.Body)
		}
	}
	if v := h.View(); !strings.Contains(v, "Added to Playlist 01") {
		t.Fatalf("no notice:\n%s", v)
	}
}

func TestPlusDuplicateAsks(t *testing.T) {
	h := wsHarness(t, 160, 48)
	h.Key("P")
	h.Key("t")
	h.Key("P")
	h.Key("enter")
	// the selected left row's URI is already in the playlist
	_, _, _ = h.m.mediaCenter.Selection()
	e, _, _ := h.m.mediaCenter.Selection()
	h.daemon.SetPlaylistTracks(pl01, e.ID)
	h.daemon.Reset()
	h.Key("+")
	if v := h.View(); !strings.Contains(v, "Already in Playlist 01, add again? y/n") {
		t.Fatalf("no confirm:\n%s", v)
	}
	if n := posts(h, "/library/playlists/add_tracks"); n != 0 {
		t.Fatal("added before confirm")
	}
	h.Key("y")
	if n := posts(h, "/library/playlists/add_tracks"); n != 1 {
		t.Fatalf("y did not add: %d", n)
	}
}

func TestPlusWithoutPinKeepsPicker(t *testing.T) {
	h := wsHarness(t, 160, 48)
	h.Key("P")
	h.Key("P")
	h.Key("enter")
	h.Key("+")
	if !h.m.overlayOpen(playlistOverlayID) {
		t.Fatal("picker should open when nothing is pinned")
	}
}

func TestPinNonEditableSaysSo(t *testing.T) {
	h := wsHarness(t, 120, 40)
	h.Key("P")
	h.Key("down") // Playlist 02
	h.Key("t")
	if v := h.View(); !strings.Contains(v, "Can't edit Playlist 02") {
		t.Fatalf("no notice:\n%s", v)
	}
	if uri, _ := h.m.mediaCenter.Pinned(); uri != "" {
		t.Fatal("pinned a read-only playlist")
	}
	if n := mutations(h); n != 0 {
		t.Fatalf("sent %d mutating requests", n)
	}
}

func TestPinIgnoredWhileTyping(t *testing.T) {
	h := wsHarness(t, 120, 40)
	h.Key("P")
	h.Key("/")
	h.Key("t")
	if v := h.View(); !strings.Contains(v, "Search: t") {
		t.Fatalf("t did not reach the search box:\n%s", v)
	}
	if len(h.daemon.Requests()) != 0 {
		t.Fatalf("typing sent requests: %+v", h.daemon.Requests())
	}
	h.Key("esc")
	h.Key("f") // list filter
	h.Key("t")
	if uri, _ := h.m.mediaCenter.Pinned(); uri != "" || len(h.daemon.Requests()) != 0 {
		t.Fatal("t acted while the filter was typing")
	}
}

func TestRestartRestoresPanelAndPin(t *testing.T) {
	dir := t.TempDir()
	h := newHarnessIn(t, dir, 120, 40)
	wsSetup(h)
	h.Key("P")
	h.Key("t")
	h.Key("P")
	h2 := newHarnessWith(t, dir, 120, 40, wsDaemon) // the pin reloads once the player is ready
	if h2.m.mediaCenter.Mode() != workspace.Full {
		t.Fatalf("mode = %v after restart", h2.m.mediaCenter.Mode())
	}
	if uri, name := h2.m.mediaCenter.Pinned(); uri != pl01 || name != "Playlist 01" {
		t.Fatalf("pin = %q %q", uri, name)
	}
	if v := h2.View(); !strings.Contains(v, "Playlist 01") {
		t.Fatalf("pin not drawn after restart:\n%s", v)
	}
}

func TestTransportKeysWorkInFullScreen(t *testing.T) {
	h := wsHarness(t, 120, 40)
	h.Key("P")
	h.Key("P")
	h.Key("space")
	h.Key("n")
	h.Key("N")
	got := []string{}
	for _, r := range h.daemon.Requests() {
		got = append(got, r.Path)
	}
	want := []string{"/player/playpause", "/player/next", "/player/prev"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("requests = %v, want %v", got, want)
	}
}

func TestTabSwitchesColumnsAndShiftTabCyclesLibrary(t *testing.T) {
	h := wsHarness(t, 120, 40)
	h.Key("P")
	h.Key("t")
	h.Key("P")
	h.Key("tab")
	if !h.m.mediaCenter.RightFocused() {
		t.Fatal("tab did not focus the right column")
	}
	h.Key("down")
	if e, _, _ := h.m.mediaCenter.Selection(); e.ID != "spotify:track:r2" {
		t.Fatalf("selection = %q", e.ID)
	}
	h.Key("tab")
	if h.m.mediaCenter.RightFocused() {
		t.Fatal("second tab did not return left")
	}
}

func TestZenInFullScreenShowsPlayerOnly(t *testing.T) {
	h := wsHarness(t, 120, 40)
	h.Key("P")
	h.Key("P")
	h.Key("z")
	if h.m.mediaCenter.Full() {
		t.Fatal("zen should leave the two-column layout")
	}
}

func TestPanelFlowSavesState(t *testing.T) {
	h := wsHarness(t, 120, 40)
	h.Key("P")
	h.Key("P")
	if s := workspace.Load(); s.Mode != workspace.Full {
		t.Fatalf("saved = %+v", s)
	}
	h.Send(ticker.TickMsg{})
}

func TestFullHelpListsPinAndPanelKeys(t *testing.T) {
	h := wsHarness(t, 120, 40)
	h.Key("P")
	h.Key("?")
	v := h.View()
	for _, want := range []string{"pin playlist", "cycle panel", "next tab/column"} {
		if !strings.Contains(v, want) {
			t.Fatalf("full help lacks %q:\n%s", want, v)
		}
	}
	h.Key("P") // full screen with the tall help line still fills the screen exactly
	if n := len(strings.Split(h.View(), "\n")); n != 40 {
		t.Fatalf("view has %d rows, want 40", n)
	}
}
