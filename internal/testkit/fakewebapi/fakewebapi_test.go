package fakewebapi_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/internal/testkit/fakewebapi"
)

func TestClientPagesFixtures(t *testing.T) {
	srv := fakewebapi.New(t)
	c := srv.Client()
	ctx := context.Background()

	playlists, err := c.GetUserPlaylists(ctx, 0)
	if err != nil {
		t.Fatalf("GetUserPlaylists: %v", err)
	}
	if len(playlists.Playlists) != 10 || playlists.Total != 12 {
		t.Fatalf("playlists page 1: got %d items, total %d; want 10, 12", len(playlists.Playlists), playlists.Total)
	}
	if playlists.Playlists[0].Name != "Playlist 01" {
		t.Fatalf("first playlist = %q, want Playlist 01", playlists.Playlists[0].Name)
	}

	tracks, err := c.GetSavedTracks(ctx, 10)
	if err != nil {
		t.Fatalf("GetSavedTracks: %v", err)
	}
	if len(tracks.Tracks) != 2 || tracks.Offset != 10 {
		t.Fatalf("saved tracks page 2: got %d items at offset %d; want 2 at 10", len(tracks.Tracks), tracks.Offset)
	}
	if tracks.Tracks[0].URI != "spotify:track:saved11" {
		t.Fatalf("first track on page 2 = %q, want spotify:track:saved11", tracks.Tracks[0].URI)
	}
}

func TestOtherRoutesServeFixtures(t *testing.T) {
	c := fakewebapi.New(t).Client()
	ctx := context.Background()

	if id, err := c.GetUserID(ctx); err != nil || id != "testuser" {
		t.Fatalf("GetUserID = %q, %v", id, err)
	}
	if p, err := c.GetSavedAlbums(ctx, 0); err != nil || len(p.Albums) == 0 {
		t.Fatalf("GetSavedAlbums = %+v, %v", p, err)
	}
	a, err := c.GetFollowedArtists(ctx, "")
	if err != nil || len(a.Artists) == 0 {
		t.Fatalf("GetFollowedArtists = %+v, %v", a, err)
	}
	if next, err := c.GetFollowedArtists(ctx, a.Artists[0].ID.String()); err != nil || len(next.Artists) != len(a.Artists)-1 {
		t.Fatalf("GetFollowedArtists(after) = %+v, %v", next, err)
	}
	if tr, err := c.GetPlaylistTracks(ctx, "spotify:playlist:pl01", 0); err != nil || len(tr) == 0 {
		t.Fatalf("GetPlaylistTracks = %v, %v", tr, err)
	}
	if p, err := c.GetAlbumTracks(ctx, "spotify:album:al01", 0); err != nil || len(p.Tracks) == 0 {
		t.Fatalf("GetAlbumTracks = %+v, %v", p, err)
	}
	if p, err := c.GetArtistAlbums(ctx, "spotify:artist:ar01", 0); err != nil || len(p.Albums) == 0 {
		t.Fatalf("GetArtistAlbums = %+v, %v", p, err)
	}
	if p, err := c.SearchTracks(ctx, "x", 0, 10); err != nil || len(p.Tracks) == 0 {
		t.Fatalf("SearchTracks = %+v, %v", p, err)
	}
	if p, err := c.SearchPlaylists(ctx, "x", 0, 10); err != nil || len(p.Playlists) == 0 {
		t.Fatalf("SearchPlaylists = %+v, %v", p, err)
	}
	if p, err := c.SearchAlbums(ctx, "x", 0, 10); err != nil || len(p.Albums) == 0 {
		t.Fatalf("SearchAlbums = %+v, %v", p, err)
	}
	if p, err := c.SearchArtists(ctx, "x", 0, 10); err != nil || len(p.Artists) == 0 {
		t.Fatalf("SearchArtists = %+v, %v", p, err)
	}
}

func TestHandleOverridesRouteAndRequestsAreRecorded(t *testing.T) {
	srv := fakewebapi.New(t)
	srv.Handle("GET /me", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":"override"}`))
	})
	c := srv.Client()

	if id, err := c.GetUserID(context.Background()); err != nil || id != "override" {
		t.Fatalf("GetUserID = %q, %v; want override", id, err)
	}
	if _, err := c.GetSavedTracks(context.Background(), 0); err != nil {
		t.Fatalf("GetSavedTracks: %v", err)
	}

	reqs := srv.Requests()
	if len(reqs) != 2 || reqs[0].URL.Path != "/me" || reqs[1].URL.Path != "/me/tracks" {
		t.Fatalf("requests = %v, want /me then /me/tracks", reqs)
	}
	if got := reqs[1].URL.Query().Get("limit"); got != "10" {
		t.Fatalf("recorded limit = %q, want 10", got)
	}
}
