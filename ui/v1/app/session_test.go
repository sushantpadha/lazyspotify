package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/session"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"github.com/dubeyKartikay/lazyspotify/internal/testkit/fakedaemon"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

const resumePlaylist = "spotify:playlist:pl1"

func savedSession(t *testing.T) session.Snapshot {
	t.Helper()
	s, err := session.New(time.Now)
	if err != nil {
		t.Fatal(err)
	}
	snap, _ := s.TakeResume()
	return snap
}

// playAndQuit plays a playlist track for 20 s with shuffle on, then quits,
// leaving a session.json in dir.
func playAndQuit(t *testing.T, dir string) {
	t.Helper()
	h := newHarnessIn(t, dir, 120, 40)
	clk := useFakeClock(t, h)
	h.Emit(trackMeta("spotify:track:one", "First Song", resumePlaylist))
	h.Emit(playingEvent)
	h.listen(clk, 14*time.Second)
	if got := savedSession(t); got.URI != "" {
		t.Fatalf("saved before 15 s: %+v", got)
	}
	h.listen(clk, time.Second)
	want := session.Snapshot{URI: "spotify:track:one", ContextURI: resumePlaylist, PositionMs: 15000}
	if got := savedSession(t); got != want {
		t.Fatalf("snapshot after 15 s = %+v, want %+v", got, want)
	}

	h.Key("s")
	h.listen(clk, 5*time.Second)
	h.Key("q")
	h.m.shutdown() // what Run does once the program exits
	want = session.Snapshot{URI: "spotify:track:one", ContextURI: resumePlaylist, PositionMs: 20000, Shuffled: true}
	if got := savedSession(t); got != want {
		t.Fatalf("snapshot after quit = %+v, want %+v", got, want)
	}
}

// playerRequests renders /player/* requests as "path body".
func playerRequests(reqs []fakedaemon.Request) []string {
	var out []string
	for _, r := range reqs {
		if strings.HasPrefix(r.Path, "/player/") {
			out = append(out, r.Path+" "+string(r.Raw))
		}
	}
	return out
}

func assertRequests(t *testing.T, what string, got, want []string) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("%s =\n%s\nwant\n%s", what, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestResumeLoadsLastTrackPaused(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)

	// The real daemon answers /player/play before the track is loaded and drops
	// a seek that arrives before then: only the play goes out at startup.
	h := newHarnessIn(t, dir, 120, 40)
	assertRequests(t, "startup requests", playerRequests(h.startup), []string{
		`/player/play {"uri":"spotify:playlist:pl1","skip_to_uri":"spotify:track:one","paused":true}`,
	})

	// The daemon reports the loaded track paused at 0: then seek and shuffle follow.
	h.Emit(trackMeta("spotify:track:one", "First Song", resumePlaylist))
	assertRequests(t, "requests after load", playerRequests(h.daemon.Requests()), []string{
		`/player/seek {"position":20000,"relative":false}`,
		`/player/shuffle_context {"shuffle_context":true}`,
	})
	if !h.m.player.Shuffled() {
		t.Fatal("shuffle state not restored")
	}
	h.Emit(models.PlayerEvent{Type: models.EventTypeSeek, Seek: &models.SeekEventData{
		URI: "spotify:track:one", Position: 20000, Duration: 200000,
	}})
	h.Emit(models.PlayerEvent{Type: models.EventTypePaused})
	if v := h.View(); !strings.Contains(v, "First Song") {
		t.Fatalf("resumed track not shown:\n%s", v)
	}
	if got := h.m.songInfo.Position; got != 20000 {
		t.Fatalf("position after the daemon's seek event = %d, want 20000", got)
	}

	// A later metadata event for the same track sends nothing more.
	h.daemon.Reset()
	h.Emit(trackMeta("spotify:track:one", "First Song", resumePlaylist))
	if got := playerRequests(h.daemon.Requests()); len(got) != 0 {
		t.Fatalf("second load re-sent %v", got)
	}

	// Loaded paused is not a play yet. Fresh tracker and session on a fake
	// clock, fed the loaded track again.
	clk := useFakeClock(t, h)
	h.Emit(trackMeta("spotify:track:one", "First Song", resumePlaylist))
	h.Emit(models.PlayerEvent{Type: models.EventTypePaused})
	h.listen(clk, time.Minute)
	if n := len(h.m.history.Tracks()); n != 0 {
		t.Fatalf("paused resumed track counted as %d play(s)", n)
	}
	h.Emit(playingEvent)
	h.listen(clk, 31*time.Second)
	if n := len(h.m.history.Tracks()); n != 1 {
		t.Fatalf("history has %d plays after playing 31 s, want 1", n)
	}
}

// The user starting something else before the resumed track loads must not get
// it seeked to the old position.
func TestResumeSeekDroppedWhenOtherTrackLoads(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)

	h := newHarnessIn(t, dir, 120, 40)
	h.Emit(trackMeta("spotify:track:other", "Other Song", ""))
	h.Emit(trackMeta("spotify:track:one", "First Song", resumePlaylist))
	if got := playerRequests(h.daemon.Requests()); len(got) != 0 {
		t.Fatalf("resume still sent %v after another track loaded", got)
	}
}

func TestResumeDisabledSendsNothing(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)
	cfg := utils.GetConfig()
	cfg.Session.Resume = false
	t.Cleanup(utils.SetConfig(cfg))

	h := newHarnessIn(t, dir, 120, 40)
	if got := playerRequests(h.startup); len(got) != 0 {
		t.Fatalf("resume=false still sent %v", got)
	}
}

func TestResumeStopsSilentlyWhenPlayFails(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)

	h := newHarnessWith(t, dir, 120, 40, func(h *harness) { h.daemon.SetStatus("/player/play", 500) })
	got := playerRequests(h.startup)
	if len(got) == 0 {
		t.Fatal("no resume play sent")
	}
	for _, r := range got { // the API client retries 5xx, so several plays are fine
		if !strings.HasPrefix(r, "/player/play ") {
			t.Fatalf("requests after failed play = %v, want plays only", got)
		}
	}
	if v := h.View(); strings.Contains(v, "Fail") || strings.Contains(v, "rror") {
		t.Fatalf("resume failure shown on screen:\n%s", v)
	}
}

// Playback transferred here (Spotify Connect) before the player is ready must not
// be cut off by loading the old snapshot.
func TestResumeSkippedWhenTrackAlreadyKnown(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)

	h := newHarnessWith(t, dir, 120, 40, func(h *harness) {
		h.Send(playerEventMsg{event: trackMeta("spotify:track:phone", "Phone Song", "")})
	})
	if got := playerRequests(h.startup); len(got) != 0 {
		t.Fatalf("resume overrode the transferred track: %v", got)
	}
	if v := h.View(); !strings.Contains(v, "Phone Song") {
		t.Fatalf("transferred track not shown:\n%s", v)
	}
}
