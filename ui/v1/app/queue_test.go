package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/internal/testkit/fakedaemon"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

func queueReqs(h *harness, path string) []fakedaemon.Request {
	var out []fakedaemon.Request
	for _, r := range h.daemon.Requests() {
		if r.Path == path {
			out = append(out, r)
		}
	}
	return out
}

func qt(uri, name, provider string) models.QueueTrack {
	return models.QueueTrack{URI: uri, Name: name, Artists: []string{"Artist"}, Provider: provider}
}

func TestQueueAddTrackRow(t *testing.T) {
	h := newHarness(t, 120, 40)
	clk := useFakeClock(t, h)
	h.Key("P")
	h.Key("tab") // Tracks
	h.Key("a")
	reqs := queueReqs(h, "/player/add_to_queue")
	if len(reqs) != 1 || reqs[0].Body["uri"] != "spotify:track:saved01" {
		t.Fatalf("add_to_queue = %+v", reqs)
	}
	if v := h.View(); !strings.Contains(v, "Queued: Track 01") {
		t.Fatalf("no notice:\n%s", v)
	}
	h.listen(clk, noticeDuration)
}

func TestQueueAddAlbumEnqueuesInOrder(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("tab")
	h.Key("tab") // Albums
	h.Key("a")
	reqs := queueReqs(h, "/player/add_to_queue")
	var got []string
	for _, r := range reqs {
		got = append(got, r.Body["uri"].(string))
	}
	want := []string{"spotify:track:altrack01", "spotify:track:altrack02", "spotify:track:altrack03"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("queued %v, want %v", got, want)
	}
	if v := h.View(); !strings.Contains(v, "(3 tracks)") {
		t.Fatalf("no notice:\n%s", v)
	}
}

func TestQueueAddPlaylistCapsAt100(t *testing.T) {
	h := newHarness(t, 120, 40)
	var tracks []models.ResolvedTrack
	for i := range 130 {
		tracks = append(tracks, models.ResolvedTrack{URI: fmt.Sprintf("spotify:track:p%03d", i), Name: "x"})
	}
	h.daemon.SetResolvedTracks(tracks)
	h.Key("P")
	h.Key("a")
	reqs := queueReqs(h, "/player/add_to_queue")
	if len(reqs) != 100 || reqs[0].Body["uri"] != "spotify:track:p000" || reqs[99].Body["uri"] != "spotify:track:p099" {
		t.Fatalf("got %d requests", len(reqs))
	}
	if v := h.View(); !strings.Contains(v, "(100 tracks)") {
		t.Fatalf("no notice:\n%s", v)
	}
}

func TestQueueAddPartialFailure(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.daemon.SetResolvedTracks([]models.ResolvedTrack{{URI: "spotify:track:a"}, {URI: "spotify:track:b"}})
	h.Key("P")
	h.daemon.SetStatus("/player/add_to_queue", 500)
	h.Key("a")
	if v := h.View(); !strings.Contains(v, "Couldn't queue") {
		t.Fatalf("no failure notice:\n%s", v)
	}
	// The client retries a 500, but must not move on to the second track.
	for _, r := range queueReqs(h, "/player/add_to_queue") {
		if r.Body["uri"] != "spotify:track:a" {
			t.Fatalf("kept going after a failure: %+v", r.Body)
		}
	}
	// Direct check of the partial wording.
	h.Send(queueAddedMsg{name: "X", queued: 1, total: 2, batch: true})
	if v := h.View(); !strings.Contains(v, "Queued 1 of 2") {
		t.Fatalf("no partial notice:\n%s", v)
	}
}

func TestQueueAddArtistAndClosedPanel(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.daemon.Reset()
	h.Key("a") // panel closed: nothing
	if len(h.daemon.Requests()) != 0 {
		t.Fatalf("requests with panel closed: %+v", h.daemon.Requests())
	}
	h.Key("P")
	h.Key("tab")
	h.Key("tab")
	h.Key("tab") // Artists
	h.Key("a")
	if v := h.View(); !strings.Contains(v, "Can't queue an artist") {
		t.Fatalf("no artist notice:\n%s", v)
	}
	if len(queueReqs(h, "/player/add_to_queue")) != 0 {
		t.Fatal("artist was queued")
	}
}

func TestQueueOverlayShowsAddedTracksGolden(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.Emit(trackMeta("spotify:track:now", "Now", "spotify:album:al1"))
	h.m.history.SetContextName("spotify:album:al1", "Some Album")
	h.Emit(trackMeta("spotify:track:now", "Now", "spotify:album:al1"))
	h.daemon.SetQueue([]models.QueueTrack{qt("spotify:track:c1", "Context One", "context"), qt("spotify:track:c2", "Context Two", "context")})
	h.Key("P")
	h.Key("tab")
	h.Key("a")
	h.Key("a")
	h.Key("esc")
	h.Key("Q")
	if !h.m.overlayOpen("queue") {
		t.Fatalf("overlay not open:\n%s", h.View())
	}
	q := h.daemon.Queue()
	if len(q) != 4 || q[0].Provider != "queue" || q[1].Provider != "queue" {
		t.Fatalf("queue = %+v", q)
	}
	v := h.View()
	assertOrder(t, v, "Next up", "saved01", "saved01", "Next from Some Album", "Context One", "Context Two")
	assertGolden(t, "queue_overlay", v)
	h.Key("Q")
	if h.m.overlay != nil {
		t.Fatal("Q did not close")
	}
}

func TestQueueOverlayEmpty(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.Key("Q")
	if v := h.View(); !strings.Contains(v, "Nothing queued") {
		t.Fatalf("no empty text:\n%s", v)
	}
	h.Key("esc")
	if h.m.overlay != nil {
		t.Fatal("esc did not close")
	}
}

func TestQueueOverlayContextFallbackName(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.daemon.SetQueue([]models.QueueTrack{qt("spotify:track:c1", "Context One", "context")})
	h.Key("Q")
	if v := h.View(); !strings.Contains(v, "Next from context") || strings.Contains(v, "Next up") {
		t.Fatalf("view:\n%s", v)
	}
}

func TestQueueOverlayEnterSkipsTo(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.daemon.SetQueue([]models.QueueTrack{
		qt("spotify:track:q1", "Queued One", "queue"),
		qt("spotify:track:c1", "Context One", "context"),
		qt("spotify:track:c2", "Context Two", "context"),
	})
	h.Key("Q")
	h.Key("down")
	h.Key("down")
	h.daemon.Reset()
	h.Key("enter")
	reqs := queueReqs(h, "/player/skip_to")
	if len(reqs) != 1 || reqs[0].Body["index"] != float64(2) || reqs[0].Body["uri"] != "spotify:track:c2" {
		t.Fatalf("skip_to = %+v", reqs)
	}
	// The list is refetched and still open.
	if len(queueReqs(h, "/player/queue")) != 1 || !h.m.overlayOpen("queue") {
		t.Fatalf("no refresh after skip: %+v", h.daemon.Requests())
	}
	if v := h.View(); strings.Contains(v, "Context One") || strings.Contains(v, "Queued One") {
		t.Fatalf("skipped rows still shown:\n%s", v)
	}
}

func TestQueueOverlayXRemovesOnlyQueuedRows(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.daemon.SetQueue([]models.QueueTrack{
		qt("spotify:track:q1", "Queued One", "queue"),
		qt("spotify:track:q2", "Queued Two", "queue"),
		qt("spotify:track:c1", "Context One", "context"),
	})
	h.Key("Q")
	h.Key("down")
	h.daemon.Reset()
	h.Key("x")
	reqs := queueReqs(h, "/player/queue/remove")
	if len(reqs) != 1 || reqs[0].Body["index"] != float64(1) || reqs[0].Body["uri"] != "spotify:track:q2" {
		t.Fatalf("remove = %+v", reqs)
	}
	if v := h.View(); strings.Contains(v, "Queued Two") || !strings.Contains(v, "Context One") {
		t.Fatalf("list not refreshed:\n%s", v)
	}

	h.Key("down") // now on the context row
	h.daemon.Reset()
	h.Key("x")
	if len(queueReqs(h, "/player/queue/remove")) != 0 {
		t.Fatal("x on a context row sent a request")
	}
}

func TestQueueOverlayStaleListing(t *testing.T) {
	h := newHarness(t, 100, 30)
	clk := useFakeClock(t, h)
	h.daemon.SetQueue([]models.QueueTrack{qt("spotify:track:q1", "Queued One", "queue")})
	h.Key("Q")
	// The listing changes behind the overlay's back.
	h.daemon.SetQueue([]models.QueueTrack{qt("spotify:track:other", "Other", "queue")})
	h.Key("x")
	if v := h.View(); !strings.Contains(v, queueStaleText) || !strings.Contains(v, "Other") {
		t.Fatalf("view:\n%s", v)
	}
	h.listen(clk, noticeDuration)
}

func TestQueueOverlayRefreshesOnMetadata(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.daemon.SetQueue([]models.QueueTrack{
		qt("spotify:track:c1", "Context One", "context"),
		qt("spotify:track:c2", "Context Two", "context"),
	})
	h.Key("Q")
	h.daemon.SetQueue([]models.QueueTrack{qt("spotify:track:c2", "Context Two", "context")})
	h.Emit(trackMeta("spotify:track:c1", "Context One", "spotify:album:al1"))
	if v := h.View(); !h.m.overlayOpen("queue") || strings.Contains(v, "Context One —") {
		t.Fatalf("overlay not refreshed:\n%s", v)
	}
}

func TestQueueLoadFailureShowsNotice(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.daemon.SetStatus("/player/queue", 500)
	h.Key("Q")
	if h.m.overlay != nil {
		t.Fatal("overlay opened on a failed load")
	}
	if v := h.View(); !strings.Contains(v, "Couldn't load the queue") {
		t.Fatalf("no notice:\n%s", v)
	}
}
