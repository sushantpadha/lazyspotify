package session

import (
	"testing"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/state"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

func TestSaverTracksPositionAndSavesEvery15s(t *testing.T) {
	t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
	clk := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	now := func() time.Time { return clk }
	s, err := New(now)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.TakeResume(); ok {
		t.Fatal("resume with no session.json")
	}
	load := func() Snapshot {
		f, err := state.Load[file](fileName)
		if err != nil {
			t.Fatal(err)
		}
		return f.Snapshot
	}

	s.OnEvent(models.PlayerEvent{Type: models.EventTypeMetadata, Metadata: &models.MetadataEventData{
		URI: "spotify:track:a", ContextURI: "spotify:artist:x", Position: 1000}})
	s.Save(false) // metadata alone (e.g. a resumed paused track) is not a play
	if got := load(); got.URI != "" {
		t.Fatalf("saved before anything played: %+v", got)
	}

	s.OnEvent(models.PlayerEvent{Type: models.EventTypePlaying})
	clk = clk.Add(10 * time.Second)
	s.Tick(true)
	if got := load(); got.URI != "" {
		t.Fatalf("saved before 15 s: %+v", got)
	}
	clk = clk.Add(5 * time.Second)
	s.Tick(true)
	want := Snapshot{URI: "spotify:track:a", PositionMs: 16000, Shuffled: true}
	if got := load(); got != want {
		t.Fatalf("tick snapshot = %+v, want %+v", got, want)
	}

	s.OnEvent(models.PlayerEvent{Type: models.EventTypeSeek, Seek: &models.SeekEventData{Position: 50000}})
	s.OnEvent(models.PlayerEvent{Type: models.EventTypePaused})
	clk = clk.Add(time.Minute) // paused time does not move the position
	s.OnEvent(models.PlayerEvent{Type: models.EventTypeMetadata, Metadata: &models.MetadataEventData{
		URI: "spotify:track:b", ContextURI: "spotify:playlist:p", Position: 0}})
	s.OnEvent(models.PlayerEvent{Type: models.EventTypePlaying})
	clk = clk.Add(3 * time.Second)
	s.Save(false)
	want = Snapshot{URI: "spotify:track:b", ContextURI: "spotify:playlist:p", PositionMs: 3000}
	if got := load(); got != want {
		t.Fatalf("quit snapshot = %+v, want %+v", got, want)
	}

	s2, _ := New(now)
	if got, ok := s2.TakeResume(); !ok || got != want {
		t.Fatalf("TakeResume = %+v %v, want %+v", got, ok, want)
	}
	if _, ok := s2.TakeResume(); ok {
		t.Fatal("TakeResume handed out twice")
	}
}

func TestStoppedResumesFromStart(t *testing.T) {
	t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
	clk := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	s, err := New(func() time.Time { return clk })
	if err != nil {
		t.Fatal(err)
	}
	s.OnEvent(models.PlayerEvent{Type: models.EventTypeMetadata, Metadata: &models.MetadataEventData{
		URI: "spotify:track:last", ContextURI: "spotify:album:a", Position: 199000}})
	s.OnEvent(models.PlayerEvent{Type: models.EventTypePlaying})
	clk = clk.Add(time.Second)
	s.OnEvent(models.PlayerEvent{Type: models.EventTypeStopped})
	clk = clk.Add(time.Minute)
	s.Save(false)
	f, err := state.Load[file](fileName)
	if err != nil {
		t.Fatal(err)
	}
	want := Snapshot{URI: "spotify:track:last", ContextURI: "spotify:album:a"}
	if f.Snapshot != want {
		t.Fatalf("snapshot after stopped = %+v, want %+v", f.Snapshot, want)
	}
}
