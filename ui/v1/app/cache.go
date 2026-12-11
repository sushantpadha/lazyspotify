package app

import (
	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/core/cache"
	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/core/settings"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
)

// E1 library cache: core/cache serves list pages from disk and refetches stale
// ones in the background. When a refetch lands, the page on screen (if it is
// that page) is reloaded in place with the cursor kept on the same row.

// registerClearCacheRow adds the settings row once; the app calls it when ready.
func registerClearCacheRow() {
	for _, a := range settings.Actions() {
		if a.ID == "clear-cache" {
			return
		}
	}
	settings.RegisterAction(settings.Action{ID: "clear-cache", Label: "Clear cache", Run: func() string {
		if err := cache.Clear(); err != nil {
			logger.Log.Warn().Err(err).Msg("clear cache failed")
			return "Couldn't clear the cache"
		}
		return "Cache cleared"
	}})
}

type cacheFeature struct {
	noFeature
	waiting bool
}

func (f *cacheFeature) ready(m *Model) tea.Cmd {
	registerClearCacheRow()
	if f.waiting || m.spotifyClient == nil {
		return nil
	}
	f.waiting = true
	return m.waitForPageRefresh()
}

func (m *Model) waitForPageRefresh() tea.Cmd {
	ch := m.spotifyClient.Refreshed()
	return func() tea.Msg { return pageRefreshedMsg(<-ch) }
}

type pageRefreshedMsg cache.Refreshed

func (f *cacheFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	r, ok := msg.(pageRefreshedMsg)
	if !ok {
		return nil, false
	}
	cmds := []tea.Cmd{m.waitForPageRefresh()}
	if req, ok := m.mediaCenter.RefreshRequest(); ok && refreshes(req, cache.Refreshed(r)) {
		cmds = append(cmds, m.handleMediaRequest(req)) // reads the fresh entry: no Web API call
	}
	return tea.Batch(cmds...), true
}

// refreshes reports whether req is the page r just replaced.
func refreshes(req common.MediaRequest, r cache.Refreshed) bool {
	switch r.Kind {
	case cache.Playlists:
		return req.Kind == common.GetUserPlaylists && decodeOffsetCursor(req.Cursor) == r.Offset
	case cache.SavedTracks:
		return req.Kind == common.GetSavedTracks && decodeOffsetCursor(req.Cursor) == r.Offset
	case cache.SavedAlbums:
		return req.Kind == common.GetSavedAlbums && decodeOffsetCursor(req.Cursor) == r.Offset
	case cache.Artists:
		return req.Kind == common.GetFollowedArtists && req.Cursor == r.After
	case cache.ArtistAlbums:
		return req.Kind == common.GetArtistAlbums && req.EntityURI == r.Key && decodeOffsetCursor(req.Cursor) == r.Offset
	case cache.AlbumTracks:
		return req.Kind == common.GetAlbumTracks && req.EntityURI == r.Key && decodeOffsetCursor(req.Cursor) == r.Offset
	}
	return false
}
