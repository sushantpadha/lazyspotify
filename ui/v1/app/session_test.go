package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/session"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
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

// playerRequests renders the startup /player/* requests as "path body".
func playerRequests(h *harness) []string {
	var out []string
	for _, r := range h.startup {
		if strings.HasPrefix(r.Path, "/player/") {
			out = append(out, r.Path+" "+string(r.Raw))
		}
	}
	return out
}

func TestResumeLoadsLastTrackPaused(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)

	h := newHarnessIn(t, dir, 120, 40)
	want := []string{
		`/player/play {"uri":"spotify:playlist:pl1","skip_to_uri":"spotify:track:one","paused":true}`,
		`/player/seek {"position":20000,"relative":false}`,
		`/player/shuffle_context {"shuffle_context":true}`,
	}
	if got := playerRequests(h); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("resume requests =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !h.m.player.Shuffled() {
		t.Fatal("shuffle state not restored")
	}

	// The daemon reports the loaded track paused: it shows, but is not a play yet.
	clk := useFakeClock(t, h)
	meta := trackMeta("spotify:track:one", "First Song", resumePlaylist)
	meta.Metadata.Position = 20000
	h.Emit(meta)
	h.Emit(models.PlayerEvent{Type: models.EventTypePaused})
	if v := h.View(); !strings.Contains(v, "First Song") {
		t.Fatalf("resumed track not shown:\n%s", v)
	}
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

func TestResumeDisabledSendsNothing(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)
	cfg := utils.GetConfig()
	cfg.Session.Resume = false
	t.Cleanup(utils.SetConfig(cfg))

	h := newHarnessIn(t, dir, 120, 40)
	if got := playerRequests(h); len(got) != 0 {
		t.Fatalf("resume=false still sent %v", got)
	}
}

func TestResumeStopsSilentlyWhenPlayFails(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)

	h := newHarnessWith(t, dir, 120, 40, func(h *harness) { h.daemon.SetStatus("/player/play", 500) })
	got := playerRequests(h)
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
	if got := playerRequests(h); len(got) != 0 {
		t.Fatalf("resume overrode the transferred track: %v", got)
	}
	if v := h.View(); !strings.Contains(v, "Phone Song") {
		t.Fatalf("transferred track not shown:\n%s", v)
	}
}
