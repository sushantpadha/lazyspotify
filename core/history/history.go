// Package history counts plays from player events and keeps the play log.
// It is not safe for concurrent use: drive it from the Bubble Tea update loop.
package history

import (
	"fmt"
	"strings"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/core/state"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

const (
	fileName      = "history.json"
	dataVersion   = 1
	defaultMax    = 500
	playThreshold = 30 * time.Second
	// restartWindowMs: metadata for the current track below this position means it restarted.
	restartWindowMs = 5000
	// placeholderName names a playlist whose real name was never learned.
	placeholderName = "Playlist"
)

// Entry is one recorded play.
type Entry struct {
	URI         string    `json:"uri"`
	Name        string    `json:"name"`
	Artists     []string  `json:"artists"`
	Album       string    `json:"album"`
	ContextURI  string    `json:"context_uri,omitempty"`
	ContextName string    `json:"context_name,omitempty"`
	PlayedAt    time.Time `json:"played_at"`
}

// Context is an album or playlist recently played from.
type Context struct {
	URI          string
	Name         string
	LastTrackURI string
	PlayedAt     time.Time
}

type file struct {
	Version int     `json:"version"`
	Entries []Entry `json:"entries"`
}

// Tracker accumulates actual playing time for the current track and records it
// once it passes 30 s or half its duration.
type Tracker struct {
	now     func() time.Time
	enabled bool
	max     int
	entries []Entry // newest first
	names   map[string]string

	cur      *models.MetadataEventData
	playing  bool
	since    time.Time // start of the unflushed playing interval
	listened time.Duration
	recorded bool
}

// New loads history.json once. On a load error the tracker still works,
// starting from an empty log. max <= 0 means 500.
func New(enabled bool, max int, now func() time.Time) (*Tracker, error) {
	if max <= 0 {
		max = defaultMax
	}
	f, err := state.Load[file](fileName)
	return &Tracker{now: now, enabled: enabled, max: max, entries: f.Entries, names: map[string]string{}}, err
}

// SetEnabled turns recording on or off live.
func (t *Tracker) SetEnabled(on bool) { t.enabled = on }

// Now is the tracker's clock, for rendering relative times consistently.
func (t *Tracker) Now() time.Time { return t.now() }

// SetContextName stashes a display name for a context the UI started playback from.
func (t *Tracker) SetContextName(contextURI, name string) {
	t.names[contextURI] = name
}

// ContextName is the display name known for a context, or "" when none is
// (never the placeholder).
func (t *Tracker) ContextName(contextURI, album string) string {
	if name := t.contextName(contextURI, album); name != placeholderName {
		return name
	}
	return ""
}

// OnEvent feeds a player event. It returns the new entry and true when the
// event caused a play to be recorded.
func (t *Tracker) OnEvent(ev models.PlayerEvent) (Entry, bool) {
	e, ok := t.Tick()
	switch ev.Type {
	case models.EventTypeMetadata:
		if m := ev.Metadata; m != nil {
			// A new track, or the same one from (near) the start, is a new
			// play-through; the daemon re-sending metadata mid-play is not.
			if t.cur == nil || m.URI != t.cur.URI || m.Position < restartWindowMs {
				t.listened, t.recorded = 0, false
			}
			t.cur = m
		}
	case models.EventTypePlaying:
		t.playing = true
	case models.EventTypePaused, models.EventTypeStopped:
		t.playing = false
	}
	// Seeks need nothing: only elapsed playing time counts, never position.
	return e, ok
}

// Tick flushes playing time up to now and records the current track if it
// crossed the threshold.
func (t *Tracker) Tick() (Entry, bool) {
	now := t.now()
	if t.playing {
		t.listened += now.Sub(t.since)
	}
	t.since = now
	if !t.enabled || t.cur == nil || t.recorded {
		return Entry{}, false
	}
	threshold := playThreshold
	if d := time.Duration(t.cur.Duration) * time.Millisecond / 2; d > 0 && d < threshold {
		threshold = d
	}
	if t.listened < threshold {
		return Entry{}, false
	}
	t.recorded = true
	return t.record(now), true
}

func (t *Tracker) record(now time.Time) Entry {
	m := t.cur
	e := Entry{URI: m.URI, Name: m.Name, Artists: m.ArtistNames, Album: m.AlbumName, PlayedAt: now}
	if models.IsReplayableContext(m.ContextURI) {
		e.ContextURI, e.ContextName = m.ContextURI, t.contextName(m.ContextURI, m.AlbumName)
	}
	t.entries = append([]Entry{e}, t.entries...)
	if len(t.entries) > t.max {
		t.entries = t.entries[:t.max]
	}
	if err := state.Save(fileName, file{Version: dataVersion, Entries: t.entries}); err != nil {
		logger.Log.Warn().Err(err).Msg("saving play history failed")
	}
	return e
}

// contextName picks a context's display name: the name stashed this run, else
// the most recent real name in the log (playback started elsewhere, or after a
// restart), else the album name, else the placeholder.
func (t *Tracker) contextName(uri, album string) string {
	if name := t.names[uri]; name != "" {
		return name
	}
	for _, e := range t.entries {
		if e.ContextURI == uri && e.ContextName != "" && e.ContextName != placeholderName {
			return e.ContextName
		}
	}
	if strings.HasPrefix(uri, "spotify:album:") && album != "" {
		return album
	}
	return placeholderName
}

// Tracks returns one entry per track at its most recent play, newest first.
func (t *Tracker) Tracks() []Entry {
	seen := map[string]bool{}
	var out []Entry
	for _, e := range t.entries {
		if !seen[e.URI] {
			seen[e.URI] = true
			out = append(out, e)
		}
	}
	return out
}

// Contexts returns albums/playlists played from, newest first, each with the
// last track played in it.
func (t *Tracker) Contexts() []Context {
	idx := map[string]int{}
	var out []Context
	for _, e := range t.entries {
		if e.ContextURI == "" {
			continue
		}
		i, seen := idx[e.ContextURI]
		if !seen {
			idx[e.ContextURI] = len(out)
			out = append(out, Context{URI: e.ContextURI, Name: e.ContextName, LastTrackURI: e.URI, PlayedAt: e.PlayedAt})
		} else if out[i].Name == placeholderName && e.ContextName != "" {
			out[i].Name = e.ContextName // an older entry knew the real name
		}
	}
	return out
}

// RelativeTime formats t relative to now: "just now", "12m ago", "3h ago",
// "yesterday", "4d ago", then the date.
func RelativeTime(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 48*time.Hour:
		return "yesterday"
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
	return t.In(now.Location()).Format("2006-01-02")
}
