// Package session remembers what was playing so the next start can resume it.
// It is not safe for concurrent use: drive it from the Bubble Tea update loop.
package session

import (
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/core/state"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

const (
	fileName     = "session.json"
	dataVersion  = 1
	SaveInterval = 15 * time.Second
)

// Snapshot is the last playing track. ContextURI is an album or playlist, or
// empty when the track played alone.
type Snapshot struct {
	URI        string `json:"uri"`
	ContextURI string `json:"context_uri,omitempty"`
	PositionMs int    `json:"position_ms"`
	Shuffled   bool   `json:"shuffled"`
}

type file struct {
	Version  int      `json:"version"`
	Snapshot Snapshot `json:"snapshot"`
}

// Saver follows player events to know the current track and position, and
// writes session.json every 15 s of playing and on quit.
type Saver struct {
	now     func() time.Time
	resume  *Snapshot // loaded at start, handed out once
	loading *Snapshot // resume sent to the daemon, waiting for its track to load
	cur     Snapshot
	played  bool // something actually played this run
	playing bool
	since   time.Time // when cur.PositionMs was last anchored
	saved   time.Time
}

// New loads session.json once. On a load error the saver still works, with
// nothing to resume.
func New(now func() time.Time) (*Saver, error) {
	s := &Saver{now: now, saved: now()}
	f, err := state.Load[file](fileName)
	if f.Snapshot.URI != "" {
		s.resume = &f.Snapshot
	}
	return s, err
}

// TakeResume returns the snapshot saved by the previous run, the first time only.
func (s *Saver) TakeResume() (Snapshot, bool) {
	r := s.resume
	s.resume = nil
	if r == nil {
		return Snapshot{}, false
	}
	return *r, true
}

// Loading records that snap's track was asked to load, so Loaded can hand it
// back once the daemon has loaded it: the daemon drops seeks sent before that.
func (s *Saver) Loading(snap Snapshot) { s.loading = &snap }

// Loaded returns the loading snapshot when ev is the first metadata event after
// Loading and is for its track. Metadata for another track drops it: the user
// started something else.
func (s *Saver) Loaded(ev models.PlayerEvent) (Snapshot, bool) {
	if s.loading == nil || ev.Type != models.EventTypeMetadata || ev.Metadata == nil {
		return Snapshot{}, false
	}
	snap := *s.loading
	s.loading = nil
	return snap, ev.Metadata.URI == snap.URI
}

// OnEvent feeds a player event.
func (s *Saver) OnEvent(ev models.PlayerEvent) {
	s.anchor()
	switch ev.Type {
	case models.EventTypeMetadata:
		if m := ev.Metadata; m != nil {
			s.cur.URI, s.cur.ContextURI, s.cur.PositionMs = m.URI, keptContext(m.ContextURI), m.Position
		}
	case models.EventTypeSeek:
		if ev.Seek != nil {
			s.cur.PositionMs = ev.Seek.Position
		}
	case models.EventTypePlaying:
		s.playing, s.played = true, true
	case models.EventTypePaused:
		s.playing = false
	case models.EventTypeStopped:
		// The context finished: resume it from the start, not 1 s before the end.
		s.playing, s.cur.PositionMs = false, 0
	}
}

// Tick saves when 15 s have passed since the last save while playing.
func (s *Saver) Tick(shuffled bool) {
	if s.playing && s.now().Sub(s.saved) >= SaveInterval {
		s.Save(shuffled)
	}
}

// Save writes the current snapshot, unless nothing has played this run.
func (s *Saver) Save(shuffled bool) {
	if !s.played || s.cur.URI == "" {
		return
	}
	s.anchor()
	s.saved = s.now()
	s.cur.Shuffled = shuffled
	if err := state.Save(fileName, file{Version: dataVersion, Snapshot: s.cur}); err != nil {
		logger.Log.Warn().Err(err).Msg("saving session failed")
	}
}

// anchor folds playing time since the last anchor into the position.
func (s *Saver) anchor() {
	now := s.now()
	if s.playing {
		s.cur.PositionMs += int(now.Sub(s.since).Milliseconds())
	}
	s.since = now
}

// keptContext keeps album and playlist contexts only, as Player.PlayTrack does.
func keptContext(uri string) string {
	if models.IsReplayableContext(uri) {
		return uri
	}
	return ""
}
