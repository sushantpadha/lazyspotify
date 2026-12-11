package app

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/core/session"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

func newSession() *session.Saver {
	s, err := session.New(time.Now)
	if err != nil {
		logger.Log.Warn().Err(err).Msg("loading last session failed; nothing to resume")
	}
	return s
}

// resumeSession loads the last session's track paused, once, after the player
// is ready. Position and shuffle follow in finishResume, once the daemon has
// loaded the track. Failures are logged only: the app starts empty.
// A track already known by then (e.g. transferred here via Spotify Connect)
// wins over the old snapshot.
func (m *Model) resumeSession() tea.Cmd {
	snap, ok := m.session.TakeResume()
	if !ok || !utils.GetConfig().Session.Resume || m.player == nil || m.playing || m.songInfo.Title != "" {
		return nil
	}
	if snap.PositionMs > 0 || snap.Shuffled {
		// ponytail: stays set if the play fails, until the next metadata event;
		// harmless unless the user then picks this same track.
		m.session.Loading(snap)
	}
	p := m.player
	return func() tea.Msg {
		if err := p.LoadTrack(context.Background(), snap.URI, snap.ContextURI); err != nil {
			logger.Log.Warn().Err(err).Str("uri", snap.URI).Msg("resuming last session failed")
		}
		return nil
	}
}

// finishResume seeks the resumed track and restores shuffle once ev reports it
// loaded. The daemon loads asynchronously after /player/play answers and
// silently drops a seek that arrives before.
func (m *Model) finishResume(ev models.PlayerEvent) tea.Cmd {
	snap, ok := m.session.Loaded(ev)
	if !ok {
		return nil
	}
	p := m.player
	return func() tea.Msg {
		ctx := context.Background()
		var err error
		if snap.PositionMs > 0 {
			err = p.Seek(ctx, snap.PositionMs, false)
		}
		if err == nil && snap.Shuffled {
			if err = p.Shuffle(ctx, true); err == nil {
				return shuffleOkMsg{}
			}
		}
		if err != nil {
			logger.Log.Warn().Err(err).Str("uri", snap.URI).Msg("resuming last session position failed")
		}
		return nil
	}
}
