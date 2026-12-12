// Package cache keeps Web API library pages on disk (through core/state) so
// lists render without spending dev-mode quota. Client wraps the six library
// calls with stale-while-revalidate; everything else, search included, passes
// straight through to the embedded client.
package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/core/state"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"github.com/dubeyKartikay/lazyspotify/spotify"
	zspotify "github.com/zmb3/spotify/v2"
)

// Kind names a family of cached pages.
type Kind string

const (
	Playlists    Kind = "playlists"
	SavedTracks  Kind = "savedtracks"
	SavedAlbums  Kind = "savedalbums"
	Artists      Kind = "artists"
	ArtistAlbums Kind = "artistalbums"
	AlbumTracks  Kind = "albumtracks"
)

const (
	dir         = "cache"
	dataVersion = 1 // this package's own entry format, inside the core/state envelope
	refetchWait = 30 * time.Second
)

type entry struct {
	V         int             `json:"v"`
	FetchedAt time.Time       `json:"fetched_at"`
	Page      json.RawMessage `json:"page"`
}

// Refreshed says a background refetch replaced one cached page. Offset
// identifies offset-paged kinds, After the followed-artists cursor.
type Refreshed struct {
	Kind   Kind
	Key    string
	Offset int
	After  string
}

// Client is the app's Web API client with a disk cache in front of the
// library calls. Methods have the shapes of spotify.SpotifyClient.
type Client struct {
	*spotify.SpotifyClient
	now       func() time.Time
	refreshed chan Refreshed

	mu       sync.Mutex
	user     string
	inflight map[string]bool
}

// New wraps api. now is the clock used for entry ages.
func New(api *spotify.SpotifyClient, now func() time.Time) *Client {
	return &Client{SpotifyClient: api, now: now, refreshed: make(chan Refreshed, 16), inflight: map[string]bool{}}
}

// Refreshed delivers one message per page a background refetch updated.
func (c *Client) Refreshed() <-chan Refreshed { return c.refreshed }

// GetUserID also scopes the cache to that account.
func (c *Client) GetUserID(ctx context.Context) (string, error) {
	id, err := c.SpotifyClient.GetUserID(ctx)
	if err == nil {
		c.mu.Lock()
		c.user = id
		c.mu.Unlock()
	}
	return id, err
}

func (c *Client) GetUserPlaylists(ctx context.Context, offset int) (*zspotify.SimplePlaylistPage, error) {
	return get(c, ctx, ref{Kind: Playlists, Offset: offset}, func(ctx context.Context) (*zspotify.SimplePlaylistPage, error) {
		return c.SpotifyClient.GetUserPlaylists(ctx, offset)
	})
}

func (c *Client) GetSavedTracks(ctx context.Context, offset int) (*zspotify.SavedTrackPage, error) {
	return get(c, ctx, ref{Kind: SavedTracks, Offset: offset}, func(ctx context.Context) (*zspotify.SavedTrackPage, error) {
		return c.SpotifyClient.GetSavedTracks(ctx, offset)
	})
}

func (c *Client) GetSavedAlbums(ctx context.Context, offset int) (*zspotify.SavedAlbumPage, error) {
	return get(c, ctx, ref{Kind: SavedAlbums, Offset: offset}, func(ctx context.Context) (*zspotify.SavedAlbumPage, error) {
		return c.SpotifyClient.GetSavedAlbums(ctx, offset)
	})
}

func (c *Client) GetFollowedArtists(ctx context.Context, after string) (*zspotify.FullArtistCursorPage, error) {
	return get(c, ctx, ref{Kind: Artists, After: after}, func(ctx context.Context) (*zspotify.FullArtistCursorPage, error) {
		return c.SpotifyClient.GetFollowedArtists(ctx, after)
	})
}

func (c *Client) GetArtistAlbums(ctx context.Context, uri string, offset int) (*zspotify.SimpleAlbumPage, error) {
	return get(c, ctx, ref{Kind: ArtistAlbums, Key: uri, Offset: offset}, func(ctx context.Context) (*zspotify.SimpleAlbumPage, error) {
		return c.SpotifyClient.GetArtistAlbums(ctx, uri, offset)
	})
}

func (c *Client) GetAlbumTracks(ctx context.Context, uri string, offset int) (*zspotify.SimpleTrackPage, error) {
	return get(c, ctx, ref{Kind: AlbumTracks, Key: uri, Offset: offset}, func(ctx context.Context) (*zspotify.SimpleTrackPage, error) {
		return c.SpotifyClient.GetAlbumTracks(ctx, uri, offset)
	})
}

type ref = Refreshed

func (c *Client) file(r ref) string {
	c.mu.Lock()
	user := c.user
	c.mu.Unlock()
	sum := sha256.Sum256([]byte(strings.Join([]string{user, r.Key, strconv.Itoa(r.Offset), r.After}, "\x00")))
	return dir + "/" + string(r.Kind) + "-" + hex.EncodeToString(sum[:8])
}

// read returns the cached page; any problem (missing, old format, undecodable) is a miss.
func read[T any](name string) (*T, time.Time, bool) {
	e, err := state.Load[entry](name)
	if err != nil || e.V != dataVersion || len(e.Page) == 0 {
		return nil, time.Time{}, false
	}
	var page T
	if json.Unmarshal(e.Page, &page) != nil {
		return nil, time.Time{}, false
	}
	return &page, e.FetchedAt, true
}

func (c *Client) write(name string, page any) {
	raw, err := json.Marshal(page)
	if err == nil {
		err = state.Save(name, entry{V: dataVersion, FetchedAt: c.now(), Page: raw})
	}
	if err != nil {
		logger.Log.Warn().Err(err).Str("entry", name).Msg("could not write cache entry")
	}
}

func get[T any](c *Client, ctx context.Context, r ref, fetch func(context.Context) (*T, error)) (*T, error) {
	cfg := utils.GetConfig()
	if !cfg.Cache.Enabled {
		return fetch(ctx)
	}
	name := c.file(r)
	if page, at, ok := read[T](name); ok {
		if c.now().Sub(at) >= cfg.CacheTTL() {
			revalidate(c, name, r, page, fetch)
		}
		return page, nil
	}
	page, err := fetch(ctx)
	if err == nil {
		c.write(name, page)
	}
	return page, err
}

// revalidate refetches one page in the background, at most one per page at a
// time. A failure keeps the cached page and says nothing.
func revalidate[T any](c *Client, name string, r ref, old *T, fetch func(context.Context) (*T, error)) {
	c.mu.Lock()
	if c.inflight[name] {
		c.mu.Unlock()
		return
	}
	c.inflight[name] = true
	c.mu.Unlock()
	go func() {
		defer func() {
			c.mu.Lock()
			delete(c.inflight, name)
			c.mu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), refetchWait)
		defer cancel()
		page, err := fetch(ctx)
		if err != nil {
			logger.Log.Debug().Err(err).Str("entry", name).Msg("cache refetch failed; keeping cached page")
			return
		}
		if snapshotsChanged(any(old), any(page)) {
			// A playlist changed: every cached playlist-list page may be stale.
			if err := Invalidate(Playlists); err != nil {
				logger.Log.Warn().Err(err).Msg("could not drop playlist cache")
			}
		}
		c.write(name, page)
		select {
		case c.refreshed <- r:
		default: // nobody is listening; the page is on disk anyway
		}
	}()
}

// snapshotsChanged reports whether a refreshed playlist-list page shows a
// different snapshot_id for any playlist the old page had.
func snapshotsChanged(old, fresh any) bool {
	o, ok1 := old.(*zspotify.SimplePlaylistPage)
	n, ok2 := fresh.(*zspotify.SimplePlaylistPage)
	if !ok1 || !ok2 {
		return false
	}
	was := map[zspotify.URI]string{}
	for _, p := range o.Playlists {
		was[p.URI] = p.SnapshotID
	}
	for _, p := range n.Playlists {
		if snap, seen := was[p.URI]; seen && snap != p.SnapshotID {
			return true
		}
	}
	return false
}

func cacheDir() (string, error) {
	base, err := state.Dir()
	return filepath.Join(base, dir), err
}

// Invalidate drops every cached page of kind, e.g. SavedTracks after a like or
// Playlists after a create/rename/delete.
func Invalidate(kind Kind) error {
	d, err := cacheDir()
	if err != nil {
		return err
	}
	files, _ := filepath.Glob(filepath.Join(d, string(kind)+"-*"))
	for _, f := range files {
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// Clear deletes the whole cache.
func Clear() error {
	d, err := cacheDir()
	if err != nil {
		return err
	}
	return os.RemoveAll(d)
}
