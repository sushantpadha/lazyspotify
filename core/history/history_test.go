package history

import (
	"fmt"
	"testing"
	"time"

	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

var t0 = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newTracker(t *testing.T, enabled bool, max int) (*Tracker, *clock) {
	t.Helper()
	c := &clock{t: t0}
	tr, err := New(enabled, max, c.now)
	if err != nil {
		t.Fatal(err)
	}
	return tr, c
}

func meta(uri, ctx string, durSec int) models.PlayerEvent { return metaAt(uri, ctx, durSec, 0) }

func metaAt(uri, ctx string, durSec, posSec int) models.PlayerEvent {
	return models.PlayerEvent{Type: models.EventTypeMetadata, Metadata: &models.MetadataEventData{
		URI: uri, ContextURI: ctx, Name: "name " + uri, ArtistNames: []string{"artist"},
		AlbumName: "album of " + uri, Duration: durSec * 1000, Position: posSec * 1000,
	}}
}

var (
	playing = models.PlayerEvent{Type: models.EventTypePlaying, Playing: &models.PlayingEventData{}}
	paused  = models.PlayerEvent{Type: models.EventTypePaused, Paused: &models.PausedEventData{}}
)

func seek(posSec int) models.PlayerEvent {
	return models.PlayerEvent{Type: models.EventTypeSeek, Seek: &models.SeekEventData{Position: posSec * 1000}}
}

// step is either an event or a clock advance followed by a Tick.
type step struct {
	ev   *models.PlayerEvent
	wait time.Duration
}

func ev(e models.PlayerEvent) step { return step{ev: &e} }
func wait(s int) step              { return step{wait: time.Duration(s) * time.Second} }

func run(tr *Tracker, c *clock, steps []step) (notified int) {
	for _, s := range steps {
		var ok bool
		if s.ev != nil {
			_, ok = tr.OnEvent(*s.ev)
		} else {
			c.advance(s.wait)
			_, ok = tr.Tick()
		}
		if ok {
			notified++
		}
	}
	return notified
}

func uris(es []Entry) []string {
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.URI
	}
	return out
}

func TestPlayCounting(t *testing.T) {
	const alb = "spotify:album:a"
	tests := []struct {
		name  string
		steps []step
		want  []string // log, newest first
	}{
		{"three tracks, one skipped at 20s", []step{
			ev(meta("t1", alb, 200)), ev(playing), wait(31),
			ev(meta("t2", alb, 200)), wait(20),
			ev(meta("t3", alb, 200)), wait(10), wait(25),
		}, []string{"t3", "t1"}},
		{"short track counts at half its length", []step{
			ev(meta("s", alb, 40)), ev(playing), wait(19), wait(1),
		}, []string{"s"}},
		{"short track not yet at half", []step{
			ev(meta("s", alb, 40)), ev(playing), wait(19),
		}, nil},
		{"paused time doesn't count", []step{
			ev(meta("t1", alb, 200)), ev(playing), wait(20), ev(paused), wait(600),
		}, nil},
		{"pause then resume adds up", []step{
			ev(meta("t1", alb, 200)), ev(playing), wait(20), ev(paused), wait(600), ev(playing), wait(10),
		}, []string{"t1"}},
		{"seek forward doesn't count as listened", []step{
			ev(meta("t1", alb, 200)), ev(playing), wait(5), ev(seek(150)), wait(5),
		}, nil},
		{"recorded once per play-through", []step{
			ev(meta("t1", alb, 200)), ev(playing), wait(31), wait(60), wait(60),
		}, []string{"t1"}},
		{"metadata resent mid-play keeps the count", []step{
			ev(meta("t1", alb, 200)), ev(playing), wait(20), ev(metaAt("t1", alb, 200, 20)), wait(15),
		}, []string{"t1"}},
		{"metadata resent after record doesn't double-record", []step{
			ev(meta("t1", alb, 200)), ev(playing), wait(31), ev(metaAt("t1", alb, 200, 31)), wait(60),
		}, []string{"t1"}},
		{"same track restarted (repeat) is a new play-through", []step{
			ev(meta("t1", alb, 200)), ev(playing), wait(31), ev(metaAt("t1", alb, 200, 4)), wait(31),
		}, []string{"t1", "t1"}},
		{"replay moves to top, both plays kept", []step{
			ev(meta("t1", alb, 200)), ev(playing), wait(31),
			ev(meta("t2", alb, 200)), wait(31),
			ev(meta("t1", alb, 200)), wait(31),
		}, []string{"t1", "t2", "t1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
			tr, c := newTracker(t, true, 500)
			n := run(tr, c, tc.steps)
			if got := uris(tr.entries); fmt.Sprint(got) != fmt.Sprint(tc.want) {
				t.Fatalf("log = %v, want %v", got, tc.want)
			}
			if n != len(tc.want) {
				t.Fatalf("notified %d times, want %d", n, len(tc.want))
			}
		})
	}
}

func TestTracksDedupe(t *testing.T) {
	t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
	tr, c := newTracker(t, true, 500)
	run(tr, c, []step{
		ev(meta("t1", "", 200)), ev(playing), wait(31),
		ev(meta("t2", "", 200)), wait(31),
		ev(meta("t1", "", 200)), wait(31),
	})
	got := tr.Tracks()
	if fmt.Sprint(uris(got)) != "[t1 t2]" {
		t.Fatalf("Tracks = %v", uris(got))
	}
	if !got[0].PlayedAt.Equal(t0.Add(93 * time.Second)) {
		t.Fatalf("t1 PlayedAt = %v, want most recent play", got[0].PlayedAt)
	}
}

func TestContexts(t *testing.T) {
	t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
	tr, c := newTracker(t, true, 500)
	tr.SetContextName("spotify:playlist:p", "Road trip")
	run(tr, c, []step{
		ev(meta("a1", "spotify:album:x", 200)), ev(playing), wait(31),
		ev(meta("a2", "spotify:album:x", 200)), wait(31),
		ev(meta("p1", "spotify:playlist:p", 200)), wait(31),
		ev(meta("s1", "spotify:search:foo", 200)), wait(31),
		ev(meta("q1", "spotify:playlist:unknown", 200)), wait(31),
	})
	got := tr.Contexts()
	want := []Context{
		{URI: "spotify:playlist:unknown", Name: "Playlist", LastTrackURI: "q1", PlayedAt: t0.Add(155 * time.Second)},
		{URI: "spotify:playlist:p", Name: "Road trip", LastTrackURI: "p1", PlayedAt: t0.Add(93 * time.Second)},
		// The name already in the log wins over this play's (fake, per-track) album name.
		{URI: "spotify:album:x", Name: "album of a1", LastTrackURI: "a2", PlayedAt: t0.Add(62 * time.Second)},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("Contexts =\n%v\nwant\n%v", got, want)
	}
	// The search play is in the log but has no context.
	if e := tr.Tracks()[1]; e.URI != "s1" || e.ContextURI != "" || e.ContextName != "" {
		t.Fatalf("search entry = %+v", e)
	}
}

func TestCapAndReload(t *testing.T) {
	t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
	tr, c := newTracker(t, true, 500)
	tr.OnEvent(playing)
	for i := range 501 {
		tr.OnEvent(meta(fmt.Sprint("t", i), "", 200))
		c.advance(31 * time.Second)
		if _, ok := tr.Tick(); !ok {
			t.Fatalf("play %d not recorded", i)
		}
	}
	tr2, err := New(true, 500, c.now)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(tr2.entries); n != 500 {
		t.Fatalf("reloaded %d entries, want 500", n)
	}
	if tr2.entries[0].URI != "t500" || tr2.entries[499].URI != "t1" {
		t.Fatalf("kept wrong end: first %s last %s", tr2.entries[0].URI, tr2.entries[499].URI)
	}
}

func TestDisabledSavesNothing(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LAZYSPOTIFY_STATE_DIR", dir)
	tr, c := newTracker(t, false, 500)
	if n := run(tr, c, []step{ev(meta("t1", "", 200)), ev(playing), wait(120)}); n != 0 {
		t.Fatalf("notified %d", n)
	}
	tr2, _ := New(true, 500, c.now)
	if len(tr.Tracks())+len(tr2.Tracks()) != 0 {
		t.Fatal("disabled tracker recorded")
	}
}

func TestRelativeTime(t *testing.T) {
	now := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	tests := []struct {
		ago  time.Duration
		want string
	}{
		{0, "just now"},
		{59 * time.Second, "just now"},
		{time.Minute, "1m ago"},
		{12 * time.Minute, "12m ago"},
		{59*time.Minute + 59*time.Second, "59m ago"},
		{time.Hour, "1h ago"},
		{3 * time.Hour, "3h ago"},
		{23 * time.Hour, "23h ago"},
		{24 * time.Hour, "yesterday"},
		{47 * time.Hour, "yesterday"},
		{48 * time.Hour, "2d ago"},
		{4 * 24 * time.Hour, "4d ago"},
		{7*24*time.Hour - time.Second, "6d ago"},
		{7 * 24 * time.Hour, "2026-12-04"},
		{10 * 24 * time.Hour, "2026-12-01"},
		{-time.Minute, "just now"}, // clock skew
	}
	for _, tc := range tests {
		if got := RelativeTime(now.Add(-tc.ago), now); got != tc.want {
			t.Errorf("RelativeTime(-%v) = %q, want %q", tc.ago, got, tc.want)
		}
	}
}

func TestPlaylistNameSurvivesRestartWithoutStash(t *testing.T) {
	t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
	const pl = "spotify:playlist:p"
	tr, c := newTracker(t, true, 500)
	tr.SetContextName(pl, "Road trip")
	run(tr, c, []step{ev(meta("p1", pl, 200)), ev(playing), wait(31)})

	// Next run: playback reaches the playlist without the UI (resume, phone).
	tr2, err := New(true, 500, c.now)
	if err != nil {
		t.Fatal(err)
	}
	run(tr2, c, []step{ev(meta("p2", pl, 200)), ev(playing), wait(31)})
	if got := tr2.Tracks()[0].ContextName; got != "Road trip" {
		t.Fatalf("new entry context name = %q, want Road trip", got)
	}
	if got := tr2.Contexts()[0].Name; got != "Road trip" {
		t.Fatalf("Contexts name = %q, want Road trip", got)
	}

	// A placeholder already in the log does not hide the older real name.
	tr2.entries[0].ContextName = placeholderName
	if got := tr2.Contexts()[0].Name; got != "Road trip" {
		t.Fatalf("Contexts name with placeholder newest = %q, want Road trip", got)
	}
}
