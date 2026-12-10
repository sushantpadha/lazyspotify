package app

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/core/session"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

func newSession() *session.Saver {
	s, err := session.New(time.Now)
	if err != nil {
		logger.Log.Warn().Err(err).Msg("loading last session failed; nothing to resume")
	}
	return s
}

// resumeSession loads the last session's track paused at its position, once,
// after the player is ready. Failures are logged only: the app starts empty.
// A track already known by then (e.g. transferred here via Spotify Connect)
// wins over the old snapshot.
func (m *Model) resumeSession() tea.Cmd {
	snap, ok := m.session.TakeResume()
	if !ok || !utils.GetConfig().Session.Resume || m.player == nil || m.playing || m.songInfo.Title != "" {
		return nil
	}
	p := m.player
	return func() tea.Msg {
		ctx := context.Background()
		err := p.LoadTrack(ctx, snap.URI, snap.ContextURI)
		if err == nil && snap.PositionMs > 0 {
			err = p.Seek(ctx, snap.PositionMs, false)
		}
		if err == nil && snap.Shuffled {
			if err = p.Shuffle(ctx, true); err == nil {
				return shuffleOkMsg{}
			}
		}
		if err != nil {
			logger.Log.Warn().Err(err).Str("uri", snap.URI).Msg("resuming last session failed")
		}
		return nil
	}
}
