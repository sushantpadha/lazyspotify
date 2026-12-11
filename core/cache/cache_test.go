package cache

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"github.com/dubeyKartikay/lazyspotify/internal/testkit/fakewebapi"
	"github.com/rs/zerolog"
)

var t0 = time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)

func TestMain(m *testing.M) {
	logger.Log = zerolog.Nop()
	os.Exit(m.Run())
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

type rig struct {
	web *fakewebapi.Server
	c   *Client
	clk *clock
}

func newRig(t *testing.T) *rig {
	t.Helper()
	t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
	cfg := utils.DefaultConfig()
	t.Cleanup(utils.SetConfig(cfg))
	r := &rig{web: fakewebapi.New(t), clk: &clock{t: t0}}
	r.c = New(r.web.Client(), r.clk.now)
	return r
}

func (r *rig) calls(path string) int {
	n := 0
	for _, q := range r.web.Requests() {
		if q.Path == path {
			n++
		}
	}
	return n
}

func waitRefreshed(t *testing.T, c *Client) Refreshed {
	t.Helper()
	select {
	case r := <-c.Refreshed():
		return r
	case <-time.After(3 * time.Second):
		t.Fatal("no refresh message")
		return Refreshed{}
	}
}

func TestFreshHitMakesNoCall(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	first, err := r.c.GetSavedTracks(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	r.clk.t = t0.Add(time.Hour)
	// a new client (a second launch) reads the same disk cache
	c2 := New(r.web.Client(), r.clk.now)
	second, err := c2.GetSavedTracks(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if n := r.calls("/me/tracks"); n != 1 {
		t.Fatalf("/me/tracks calls = %d, want 1", n)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("cached page differs from fetched page:\n%+v\n%+v", first, second)
	}
}

func TestEveryKindRoundTripsAndHits(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	calls := map[string]func(*Client) (any, error){
		"/me/playlists":       func(c *Client) (any, error) { return c.GetUserPlaylists(ctx, 0) },
		"/me/tracks":          func(c *Client) (any, error) { return c.GetSavedTracks(ctx, 0) },
		"/me/albums":          func(c *Client) (any, error) { return c.GetSavedAlbums(ctx, 0) },
		"/me/following":       func(c *Client) (any, error) { return c.GetFollowedArtists(ctx, "") },
		"/artists/ar1/albums": func(c *Client) (any, error) { return c.GetArtistAlbums(ctx, "spotify:artist:ar1", 0) },
		"/albums/al1/tracks":  func(c *Client) (any, error) { return c.GetAlbumTracks(ctx, "spotify:album:al1", 0) },
	}
	for path, call := range calls {
		want, err := call(r.c)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		got, err := call(New(r.web.Client(), r.clk.now))
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if n := r.calls(path); n != 1 {
			t.Errorf("%s calls = %d, want 1", path, n)
		}
		if !reflect.DeepEqual(want, got) {
			t.Errorf("%s: cached page differs from fetched page", path)
		}
	}
}

func TestStaleReturnsCachedAndRefetchesOnce(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	if _, err := r.c.GetSavedAlbums(ctx, 0); err != nil {
		t.Fatal(err)
	}
	r.clk.t = t0.Add(7 * time.Hour)
	for range 3 { // repeated reads while the refetch is pending must not pile up
		if _, err := r.c.GetSavedAlbums(ctx, 0); err != nil {
			t.Fatal(err)
		}
	}
	got := waitRefreshed(t, r.c)
	if got.Kind != SavedAlbums || got.Offset != 0 {
		t.Fatalf("refreshed = %+v", got)
	}
	if n := r.calls("/me/albums"); n != 2 {
		t.Fatalf("/me/albums calls = %d, want 2 (initial + one refetch)", n)
	}
	// the refetch restamped the entry: a read now is fresh
	if _, err := r.c.GetSavedAlbums(ctx, 0); err != nil {
		t.Fatal(err)
	}
	if n := r.calls("/me/albums"); n != 2 {
		t.Fatalf("/me/albums calls = %d after refresh, want 2", n)
	}
}

func TestFailedRefetchKeepsCachedPageSilently(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	want, _ := r.c.GetSavedTracks(ctx, 0)
	var hit atomic.Int32
	r.web.Handle("GET /me/tracks", func(w http.ResponseWriter, _ *http.Request) {
		hit.Add(1)
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	r.clk.t = t0.Add(7 * time.Hour)
	got, err := r.c.GetSavedTracks(ctx, 0)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got err=%v, page equal=%v", err, reflect.DeepEqual(got, want))
	}
	select {
	case m := <-r.c.Refreshed():
		t.Fatalf("unexpected refresh %+v", m)
	case <-time.After(300 * time.Millisecond):
	}
	if hit.Load() == 0 {
		t.Fatal("refetch never ran")
	}
}

func servePlaylists(r *rig, snapshot *atomic.Value) {
	r.web.Handle("GET /me/playlists", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"items":[{"id":"a","uri":"spotify:playlist:a","name":"A","snapshot_id":%q}],"offset":0,"limit":10,"total":11}`, snapshot.Load())
	})
}

func TestChangedSnapshotDropsPlaylistPages(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	var snap atomic.Value
	snap.Store("s1")
	servePlaylists(r, &snap)
	if _, err := r.c.GetUserPlaylists(ctx, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := r.c.GetUserPlaylists(ctx, 10); err != nil { // a second cached page
		t.Fatal(err)
	}
	r.clk.t = t0.Add(7 * time.Hour)
	snap.Store("s2")
	if _, err := r.c.GetUserPlaylists(ctx, 0); err != nil {
		t.Fatal(err)
	}
	waitRefreshed(t, r.c)
	before := r.calls("/me/playlists")
	if _, err := r.c.GetUserPlaylists(ctx, 0); err != nil { // refreshed page stays cached
		t.Fatal(err)
	}
	if _, err := r.c.GetUserPlaylists(ctx, 10); err != nil { // dropped page refetches
		t.Fatal(err)
	}
	if n := r.calls("/me/playlists") - before; n != 1 {
		t.Fatalf("calls after snapshot change = %d, want 1 (only the dropped page)", n)
	}
}

func TestSameSnapshotKeepsOtherPages(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	var snap atomic.Value
	snap.Store("s1")
	servePlaylists(r, &snap)
	r.c.GetUserPlaylists(ctx, 0)
	r.c.GetUserPlaylists(ctx, 10)
	r.clk.t = t0.Add(7 * time.Hour)
	r.c.GetUserPlaylists(ctx, 0)
	waitRefreshed(t, r.c)
	before := r.calls("/me/playlists")
	r.c.GetUserPlaylists(ctx, 10)
	if n := r.calls("/me/playlists") - before; n != 0 {
		t.Fatalf("page 2 refetched without a snapshot change (%d calls)", n)
	}
}

func TestCorruptOrOldEntryRefetches(t *testing.T) {
	for name, content := range map[string]string{
		"garbage":     "not json at all",
		"old version": `{"version":1,"data":{"v":0,"fetched_at":"2026-12-12T09:00:00Z","page":{"items":[]}}}`,
		"bad page":    `{"version":1,"data":{"v":1,"fetched_at":"2026-12-12T09:00:00Z","page":[1,2]}}`,
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			ctx := context.Background()
			r.c.GetSavedTracks(ctx, 0)
			files, _ := filepath.Glob(filepath.Join(os.Getenv("LAZYSPOTIFY_STATE_DIR"), "cache", "savedtracks-*"))
			if len(files) != 1 {
				t.Fatalf("cache files = %v", files)
			}
			if err := os.WriteFile(files[0], []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			page, err := r.c.GetSavedTracks(ctx, 0)
			if err != nil || page == nil || len(page.Tracks) == 0 {
				t.Fatalf("page=%v err=%v", page, err)
			}
			if n := r.calls("/me/tracks"); n != 2 {
				t.Fatalf("calls = %d, want 2", n)
			}
		})
	}
}

func TestDisabledBypassesCache(t *testing.T) {
	r := newRig(t)
	cfg := utils.GetConfig()
	cfg.Cache.Enabled = false
	utils.SetConfig(cfg)
	for range 2 {
		r.c.GetSavedTracks(context.Background(), 0)
	}
	if n := r.calls("/me/tracks"); n != 2 {
		t.Fatalf("calls = %d, want 2", n)
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("LAZYSPOTIFY_STATE_DIR"), "cache")); err == nil {
		t.Fatal("cache written while disabled")
	}
}

func TestTTLFromConfig(t *testing.T) {
	r := newRig(t)
	cfg := utils.GetConfig()
	cfg.Cache.TTL = "1m"
	utils.SetConfig(cfg)
	r.c.GetSavedTracks(context.Background(), 0)
	r.clk.t = t0.Add(2 * time.Minute)
	r.c.GetSavedTracks(context.Background(), 0)
	waitRefreshed(t, r.c)
}

func TestInvalidateAndClear(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	r.c.GetSavedTracks(ctx, 0)
	r.c.GetSavedTracks(ctx, 10)
	r.c.GetSavedAlbums(ctx, 0)
	if err := Invalidate(SavedTracks); err != nil {
		t.Fatal(err)
	}
	r.c.GetSavedAlbums(ctx, 0) // untouched kind: still a hit
	if n := r.calls("/me/albums"); n != 1 {
		t.Fatalf("albums calls = %d, want 1", n)
	}
	r.c.GetSavedTracks(ctx, 0)
	r.c.GetSavedTracks(ctx, 10)
	if n := r.calls("/me/tracks"); n != 4 {
		t.Fatalf("tracks calls = %d, want 4", n)
	}
	if err := Clear(); err != nil {
		t.Fatal(err)
	}
	r.c.GetSavedAlbums(ctx, 0)
	if n := r.calls("/me/albums"); n != 2 {
		t.Fatalf("albums calls after Clear = %d, want 2", n)
	}
	if err := Clear(); err != nil { // clearing an empty cache is fine
		t.Fatal(err)
	}
}

func TestSearchIsNeverCached(t *testing.T) {
	r := newRig(t)
	for range 2 {
		if _, err := r.c.SearchTracks(context.Background(), "x", 0, 10); err != nil {
			t.Fatal(err)
		}
	}
	if n := r.calls("/search"); n != 2 {
		t.Fatalf("search calls = %d, want 2", n)
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("LAZYSPOTIFY_STATE_DIR"), "cache")); err == nil {
		t.Fatal("search wrote to the cache")
	}
}
