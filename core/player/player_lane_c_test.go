package player

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/internal/testkit/fakedaemon"
	"github.com/dubeyKartikay/lazyspotify/librespot"
)

func TestLaneCWrappers(t *testing.T) {
	d := fakedaemon.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p := NewWithLibrespot(librespot.Connect(ctx, d.URL()))
	d.SetLiked("spotify:track:a")
	d.SetPlaylistTracks("spotify:playlist:p", "spotify:track:a")

	liked, err := p.Liked(ctx, []string{"spotify:track:a", "spotify:track:b"})
	if err != nil || !liked["spotify:track:a"] || liked["spotify:track:b"] {
		t.Fatalf("Liked = %v, %v", liked, err)
	}
	has, err := p.PlaylistContains(ctx, "spotify:playlist:p", []string{"spotify:track:a", "spotify:track:b"})
	if err != nil || !has["spotify:track:a"] || has["spotify:track:b"] {
		t.Fatalf("PlaylistContains = %v, %v", has, err)
	}
	if err := p.SetRepeatTrack(ctx, true); err != nil {
		t.Fatal(err)
	}
	if st, err := p.Status(ctx); err != nil || !st.RepeatTrack {
		t.Fatalf("Status = %+v, %v", st, err)
	}
}

func TestLaneCWrappersTurnBadStatusIntoError(t *testing.T) {
	d := fakedaemon.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p := NewWithLibrespot(librespot.Connect(ctx, d.URL()))
	d.SetStatus("/player/add_to_queue", http.StatusBadRequest)
	if err := p.AddToQueue(ctx, "spotify:track:a"); err == nil {
		t.Fatal("AddToQueue error = nil, want status error")
	}
	if err := (*Player)(nil).SetOutput(ctx, ""); err == nil {
		t.Fatal("nil player: error = nil")
	}
}

func TestPostErrors(t *testing.T) {
	d := fakedaemon.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p := NewWithLibrespot(librespot.Connect(ctx, d.URL()))

	d.SetStatus("/player/skip_to", http.StatusConflict)
	var se *StatusError
	if err := p.SkipTo(ctx, 0, "spotify:track:a"); !errors.As(err, &se) || se.Code != http.StatusConflict {
		t.Fatalf("409: err = %v, want StatusError{409}", err)
	}
	d.SetStatus("/player/skip_to", http.StatusNoContent)
	if err := p.SkipTo(ctx, 0, "spotify:track:a"); !errors.Is(err, librespot.ErrNoSession) {
		t.Fatalf("204: err = %v, want ErrNoSession", err)
	}
}
