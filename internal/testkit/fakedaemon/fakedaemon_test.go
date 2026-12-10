package fakedaemon_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/player"
	"github.com/dubeyKartikay/lazyspotify/internal/testkit/fakedaemon"
	"github.com/dubeyKartikay/lazyspotify/librespot"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

func newPlayer(t *testing.T, s *fakedaemon.Server) *player.Player {
	t.Helper()
	p := player.NewWithLibrespot(librespot.Connect(context.Background(), s.URL()))
	t.Cleanup(func() { p.Destroy(context.Background()) })
	if err := p.WaitTillReady(); err != nil {
		t.Fatalf("WaitTillReady() = %v, want nil", err)
	}
	return p
}

func TestPlayerRequestsAreRecorded(t *testing.T) {
	s := fakedaemon.New(t)
	p := newPlayer(t, s)
	s.Reset()

	ctx := context.Background()
	if err := p.PlayTrack(ctx, "spotify:track:t1", "spotify:playlist:p1"); err != nil {
		t.Fatalf("PlayTrack() = %v", err)
	}
	if err := p.Next(ctx); err != nil {
		t.Fatalf("Next() = %v", err)
	}

	got := s.Requests()
	if len(got) != 2 {
		t.Fatalf("Requests() = %+v, want 2 requests", got)
	}
	if got[0].Method != http.MethodPost || got[0].Path != "/player/play" {
		t.Fatalf("request[0] = %s %s, want POST /player/play", got[0].Method, got[0].Path)
	}
	wantBody := map[string]any{"uri": "spotify:playlist:p1", "skip_to_uri": "spotify:track:t1", "paused": false}
	if !reflect.DeepEqual(got[0].Body, wantBody) {
		t.Fatalf("request[0].Body = %v, want %v", got[0].Body, wantBody)
	}
	if got[1].Method != http.MethodPost || got[1].Path != "/player/next" || got[1].Body != nil {
		t.Fatalf("request[1] = %+v, want POST /player/next with no body", got[1])
	}
}

func TestSetStatusForcesError(t *testing.T) {
	s := fakedaemon.New(t)
	p := newPlayer(t, s)
	s.SetStatus("/player/playpause", http.StatusConflict)
	if err := p.PlayPause(context.Background()); err == nil {
		t.Fatal("PlayPause() = nil, want error")
	}
	if err := p.Next(context.Background()); err != nil {
		t.Fatalf("Next() = %v, want nil", err)
	}
}

func TestEmitReachesPlayerEvents(t *testing.T) {
	s := fakedaemon.New(t)
	p := newPlayer(t, s)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.WaitConnected(ctx); err != nil {
		t.Fatalf("WaitConnected() = %v", err)
	}

	s.Emit(models.PlayerEvent{
		Type:     models.EventTypeMetadata,
		Metadata: &models.MetadataEventData{URI: "spotify:track:t1", Name: "Song", ArtistNames: []string{"A"}, Duration: 1000},
	})

	select {
	case ev := <-p.Events():
		if ev.Type != models.EventTypeMetadata || ev.Metadata == nil || ev.Metadata.Name != "Song" || ev.Metadata.URI != "spotify:track:t1" {
			t.Fatalf("event = %+v, want metadata for Song", ev)
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for event")
	}
}
