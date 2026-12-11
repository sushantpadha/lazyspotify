package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/history"
	"github.com/dubeyKartikay/lazyspotify/core/session"
	"github.com/dubeyKartikay/lazyspotify/core/ticker"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

var recentT0 = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

// useFakeClock swaps the model's tracker for one on a fake clock (same state dir).
func useFakeClock(t *testing.T, h *harness) *fakeClock {
	t.Helper()
	c := &fakeClock{t: recentT0}
	tr, err := history.New(true, 500, c.now)
	if err != nil {
		t.Fatal(err)
	}
	h.m.history = tr
	h.m.now = c.now
	if h.m.session, err = session.New(c.now); err != nil {
		t.Fatal(err)
	}
	return c
}

// listen advances the fake clock and delivers the app tick that drives Tracker.Tick.
func (h *harness) listen(c *fakeClock, d time.Duration) {
	h.t.Helper()
	c.t = c.t.Add(d)
	h.Send(ticker.TickMsg{})
}

func trackMeta(uri, name, ctx string) models.PlayerEvent {
	return models.PlayerEvent{Type: models.EventTypeMetadata, Metadata: &models.MetadataEventData{
		URI: uri, Name: name, ContextURI: ctx, ArtistNames: []string{"Some Artist"},
		AlbumName: "Some Album", Duration: 200000,
	}}
}

var playingEvent = models.PlayerEvent{Type: models.EventTypePlaying, Playing: &models.PlayingEventData{}}

// openRecent opens the library and tabs from Playlists to Recent.
func (h *harness) openRecent() {
	h.t.Helper()
	h.Key("P")
	for range 4 {
		h.Key("tab")
	}
}

func assertOrder(t *testing.T, view string, want ...string) {
	t.Helper()
	rest := view
	for _, s := range want {
		_, after, ok := strings.Cut(rest, s)
		if !ok {
			t.Fatalf("want %q in order %v in view:\n%s", s, want, view)
		}
		rest = after
	}
}

func TestRecentTracksRecordLiveAndSurviveRestart(t *testing.T) {
	dir := t.TempDir()
	h := newHarnessIn(t, dir, 120, 40)
	clk := useFakeClock(t, h)
	h.openRecent()

	const alb = "spotify:album:alb1"
	h.Emit(trackMeta("spotify:track:one", "First Song", alb))
	h.Emit(playingEvent)
	h.listen(clk, 31*time.Second)
	h.Emit(trackMeta("spotify:track:two", "Skipped Song", alb))
	h.listen(clk, 20*time.Second)
	h.Emit(trackMeta("spotify:track:three", "Third Song", ""))
	h.listen(clk, 31*time.Second)
	clk.t = clk.t.Add(3 * time.Hour) // ages "First Song" in the next refresh
	h.Key("tab")                     // Recent -> Playlists
	for range 4 {
		h.Key("tab")
	}

	v := h.View()
	if strings.Contains(v, "Skipped Song") {
		t.Fatalf("skipped track recorded:\n%s", v)
	}
	assertOrder(t, v, "Third Song — Some", "3h ago", "First Song — Some", "3h ago · Some Album")
	assertGolden(t, "recent_tracks_120x40", v)

	// enter on a track from an album plays it inside the album; on one played
	// alone, alone. The cursor stayed on "First Song" while plays were recorded.
	h.daemon.Reset()
	h.Key("enter")
	h.Key("P") // the library reopens on Recent
	h.Key("up")
	h.Key("enter")
	assertPlayBodies(t, h, [][2]string{
		{alb, "spotify:track:one"},
		{"spotify:track:three", ""},
	})

	h2 := newHarnessIn(t, dir, 120, 40)
	h2.openRecent()
	assertOrder(t, h2.View(), "Third Song", "First Song")
}

func TestRecentContextsShowStashedPlaylistName(t *testing.T) {
	h := newHarness(t, 120, 40)
	clk := useFakeClock(t, h)
	h.daemon.SetResolvedTracks([]models.ResolvedTrack{{URI: "spotify:track:p1", Name: "Road Song", Artists: []string{"Some Artist"}}})

	// Play a track from inside "Playlist 01" through the UI: that stashes its name.
	h.Key("P")
	h.Key("enter")
	h.Key("enter")
	const pl = "spotify:playlist:pl01"
	h.Emit(trackMeta("spotify:track:p1", "Road Song", pl))
	h.Emit(playingEvent)
	h.listen(clk, 31*time.Second)
	h.Emit(trackMeta("spotify:track:a1", "Album Song", "spotify:album:alb1"))
	h.listen(clk, 31*time.Second)

	h.openRecent()
	h.Key("R")
	v := h.View()
	assertOrder(t, v, "Recent contexts", "Some Album", "just now", "Playlist 01", "just now")
	assertGolden(t, "recent_contexts_120x40", v)

	h.daemon.Reset()
	h.Key("down")
	h.Key("enter")
	assertPlayBodies(t, h, [][2]string{{pl, "spotify:track:p1"}})

	h.Key("P")
	h.Key("R")
	if v := h.View(); !strings.Contains(v, "Recent tracks") {
		t.Fatalf("R did not flip back to tracks:\n%s", v)
	}
}

// assertPlayBodies checks the /player/play requests' {uri, skip_to_uri} in order.
func assertPlayBodies(t *testing.T, h *harness, want [][2]string) {
	t.Helper()
	var got [][2]string
	for _, r := range h.daemon.Requests() {
		if r.Path == "/player/play" {
			got = append(got, [2]string{fmt.Sprint(r.Body["uri"]), fmt.Sprint(r.Body["skip_to_uri"])})
		}
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("play bodies = %v, want %v", got, want)
	}
}

func TestRecentKeepsSelectionWhenPlayRecorded(t *testing.T) {
	h := newHarness(t, 120, 40)
	clk := useFakeClock(t, h)
	h.Emit(playingEvent)
	for _, n := range []string{"one", "two", "three", "four"} {
		h.Emit(trackMeta("spotify:track:"+n, "Song "+n, ""))
		h.listen(clk, 31*time.Second)
	}
	h.openRecent()
	h.Key("down")
	h.Key("down") // row 3: "Song two"

	h.Emit(trackMeta("spotify:track:five", "Song five", ""))
	h.listen(clk, 31*time.Second) // recorded: Recent refreshes with a new top row

	h.daemon.Reset()
	h.Key("enter")
	assertPlayBodies(t, h, [][2]string{{"spotify:track:two", ""}})
}

func TestSearchFromRecentSearchesTracks(t *testing.T) {
	h := newHarness(t, 120, 40)
	clk := useFakeClock(t, h)
	h.Emit(trackMeta("spotify:track:one", "Song one", "spotify:album:a"))
	h.Emit(playingEvent)
	h.listen(clk, 31*time.Second)
	h.openRecent()
	h.Key("R") // contexts view

	h.Key("/")
	for _, r := range "road" {
		h.Key(string(r))
	}
	h.Key("enter")
	searched := false
	for _, r := range h.web.Requests() {
		searched = searched || (r.Path == "/search" && r.Query.Get("q") == "road" && r.Query.Get("type") == "track")
	}
	if !searched {
		t.Fatalf("search from Recent sent no track search: %v", h.web.Requests())
	}
	if v := h.View(); !strings.Contains(v, "Tracks") || strings.Contains(v, "Recent contexts") {
		t.Fatalf("focus did not move to Tracks:\n%s", v)
	}

	// Recent keeps its contexts view across the search.
	h.Key("tab")
	h.Key("tab")
	h.Key("tab")
	if v := h.View(); !strings.Contains(v, "Recent contexts") {
		t.Fatalf("search reset Recent's view:\n%s", v)
	}
}
