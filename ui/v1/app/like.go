package app

import (
	"context"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/core/cache"
	"github.com/dubeyKartikay/lazyspotify/core/library"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

// C3 like (ticket 04): L toggles Liked Songs, the heart in the display.
type likeFeature struct {
	noFeature
	likes library.Likes
}

// likedFetchMsg is the async answer to "is the playing track liked?".
type likedFetchMsg struct {
	uri   string
	liked bool
}

// likeToggleMsg is the result of a toggle. optimistic means the cache was
// already flipped, so a failure rolls it back to prev.
type likeToggleMsg struct {
	uri, title string
	want, prev bool
	optimistic bool
	err        error
}

const likeTimeout = 10 * time.Second

func (f *likeFeature) event(m *Model, ev models.PlayerEvent) tea.Cmd {
	if ev.Type != models.EventTypeMetadata || m.songInfo.URI == "" || m.player == nil {
		return nil
	}
	uri := m.songInfo.URI
	if liked, known := f.likes.Get(uri); known {
		f.apply(m, liked)
		return nil
	}
	p := m.player
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), likeTimeout)
		defer cancel()
		res, err := p.Liked(ctx, []string{uri})
		if err != nil {
			return nil
		}
		return likedFetchMsg{uri: uri, liked: res[uri]}
	}
}

// apply shows the heart for the playing track. A running notice keeps the
// display; expireNotice redraws from songInfo.
func (f *likeFeature) apply(m *Model, liked bool) {
	m.songInfo.Liked = liked
	if m.noticeUntil.IsZero() {
		m.mediaCenter.SetDisplayFromSong(m.songInfo)
	}
}

func (f *likeFeature) key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if !key.Matches(msg, m.keys.Like) {
		return nil, false
	}
	t, ok := m.target()
	if !ok {
		return nil, true
	}
	if !t.IsTrack() {
		m.showNotice("Select a track to like")
		return nil, true
	}
	if m.player == nil {
		return nil, true
	}
	uri, title := t.Entity.ID, t.Entity.Name
	if t.FromRow {
		title, _, _ = strings.Cut(title, " — ") // Recent rows are "Title — Artist"
	}
	p := m.player
	cached, known := f.likes.Get(uri)
	if known {
		f.set(m, uri, !cached)
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), likeTimeout)
		defer cancel()
		prev := cached
		if !known {
			res, err := p.Liked(ctx, []string{uri})
			if err != nil {
				return likeToggleMsg{err: err}
			}
			prev = res[uri]
		}
		err := p.SetLiked(ctx, []string{uri}, !prev)
		return likeToggleMsg{uri: uri, title: title, want: !prev, prev: prev, optimistic: known, err: err}
	}, true
}

func (f *likeFeature) set(m *Model, uri string, liked bool) {
	f.likes.Set(uri, liked)
	if uri == m.songInfo.URI {
		f.apply(m, liked)
	}
}

func (f *likeFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case likedFetchMsg:
		if _, known := f.likes.Get(msg.uri); !known { // a toggle meanwhile wins
			f.likes.Set(msg.uri, msg.liked)
			if msg.uri == m.songInfo.URI { // track may have changed meanwhile
				f.apply(m, msg.liked)
			}
		}
	case likeToggleMsg:
		switch {
		case msg.err != nil:
			if msg.optimistic {
				f.set(m, msg.uri, msg.prev)
			}
			m.showNotice("Couldn't update Liked Songs")
		default:
			_ = cache.Invalidate(cache.SavedTracks)
			f.set(m, msg.uri, msg.want)
			if msg.want {
				m.showNotice("Liked " + msg.title)
			} else {
				m.showNotice("Removed " + msg.title + " from Liked Songs")
			}
		}
	default:
		return nil, false
	}
	return nil, true
}
