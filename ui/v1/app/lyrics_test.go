package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/charmbracelet/x/ansi"

	corelyrics "github.com/dubeyKartikay/lazyspotify/core/lyrics"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

// lyricsInUse is set by useLyrics; otherwise the harness disables lyrics.
var lyricsInUse bool

const fixtureLRC = "[00:10.00]Line ten\n[00:20.00]Line twenty\n[00:30.00]Line thirty\n[00:40.00]Line forty\n" +
	"[00:42.00]Line forty-two\n[00:50.00]Line fifty\n[01:00.00]Line sixty\n[01:10.00]Line seventy\n"

// useLyrics enables lyrics for the next harness, served by an httptest LRCLIB
// stand-in (handler) so nothing reaches lrclib.net. It returns the request count.
func useLyrics(t *testing.T, handler http.HandlerFunc) *atomic.Int32 {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		handler(w, r)
	}))
	t.Cleanup(srv.Close)
	cfg := utils.GetConfig()
	cfg.Lyrics.Enabled = true
	t.Cleanup(utils.SetConfig(cfg))
	prev := newLyricsProvider
	newLyricsProvider = func() corelyrics.Provider { return &corelyrics.LRCLIB{BaseURL: srv.URL} }
	lyricsInUse = true
	t.Cleanup(func() { newLyricsProvider, lyricsInUse = prev, false })
	return &n
}

func syncedHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(`{"syncedLyrics":` + jsonString(fixtureLRC) + `}`))
}

func jsonString(s string) string {
	return `"` + strings.NewReplacer("\n", `\n`, `"`, `\"`).Replace(s) + `"`
}

func metaAt(uri string, posMs int) models.PlayerEvent {
	ev := trackMeta(uri, "Test Song", "")
	ev.Metadata.Position = posMs
	return ev
}

// lineRow returns the screen row holding text, and whether it is bold in the raw view.
func lineRow(t *testing.T, h *harness, text string) (row int, bold bool) {
	t.Helper()
	for i, l := range strings.Split(h.m.View().Content, "\n") {
		if strings.TrimSpace(ansi.Strip(l)) == text {
			return i, strings.Contains(l, "\x1b[1m")
		}
	}
	t.Fatalf("%q not on screen:\n%s", text, h.View())
	return
}

func TestLyricsHighlightFollowsPosition(t *testing.T) {
	useLyrics(t, syncedHandler)
	h := newHarness(t, 120, 40)
	h.Emit(metaAt("spotify:track:one", 42000))
	assertGolden(t, "lyrics_120x40", h.View())
	if _, bold := lineRow(t, h, "Line forty-two"); !bold {
		t.Fatal("current line not highlighted")
	}
	if _, bold := lineRow(t, h, "Line forty"); bold {
		t.Fatal("previous line highlighted")
	}

	h.Emit(models.PlayerEvent{Type: models.EventTypeSeek, Seek: &models.SeekEventData{Position: 62000, Duration: 200000}})
	if _, bold := lineRow(t, h, "Line sixty"); !bold {
		t.Fatalf("highlight did not follow the seek:\n%s", h.View())
	}
}

func TestLyricsZenAndSmallScreens(t *testing.T) {
	useLyrics(t, syncedHandler)
	h := newHarness(t, 80, 24)
	h.Emit(metaAt("spotify:track:one", 42000))
	if strings.Contains(h.View(), "Line forty-two") {
		t.Fatalf("pane shown with no free rows:\n%s", h.View())
	}
	h.Key("z")
	if !strings.Contains(h.View(), "Line forty-two") {
		t.Fatalf("pane missing in zen mode:\n%s", h.View())
	}
}

func TestLyricsToggleSurvivesRestart(t *testing.T) {
	useLyrics(t, syncedHandler)
	dir := t.TempDir()
	h := newHarnessIn(t, dir, 120, 40)
	h.Emit(metaAt("spotify:track:one", 42000))
	h.Key("y")
	if strings.Contains(h.View(), "Line forty-two") {
		t.Fatal("pane still shown after y")
	}
	h = newHarnessIn(t, dir, 120, 40)
	h.Emit(metaAt("spotify:track:one", 42000))
	if strings.Contains(h.View(), "Line forty-two") {
		t.Fatal("toggle off was not remembered")
	}
	h.Key("y")
	if !strings.Contains(h.View(), "Line forty-two") {
		t.Fatalf("pane not back after y:\n%s", h.View())
	}
}

func TestLyricsCacheAvoidsSecondRequest(t *testing.T) {
	calls := useLyrics(t, syncedHandler)
	h := newHarness(t, 120, 40)
	h.Emit(metaAt("spotify:track:one", 0))
	h.Emit(metaAt("spotify:track:two", 0))
	h.Emit(metaAt("spotify:track:one", 0))
	if n := calls.Load(); n != 2 {
		t.Fatalf("%d requests, want 2", n)
	}
}

func TestLyricsNotFound(t *testing.T) {
	useLyrics(t, http.NotFound)
	h := newHarness(t, 120, 40)
	h.Emit(metaAt("spotify:track:one", 0))
	if !strings.Contains(h.View(), "no lyrics") {
		t.Fatalf("missing 'no lyrics':\n%s", h.View())
	}
}

func TestLyricsPlainScrollKeys(t *testing.T) {
	useLyrics(t, func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		for i := range 30 {
			b.WriteString("plain " + string(rune('A'+i%26)) + string(rune('a'+i/26)) + `\n`)
		}
		w.Write([]byte(`{"plainLyrics":"` + b.String() + `"}`))
	})
	h := newHarness(t, 120, 40)
	h.Emit(metaAt("spotify:track:one", 0))
	if !strings.Contains(h.View(), "plain Aa") {
		t.Fatalf("plain lyrics not from the top:\n%s", h.View())
	}
	h.Key("ctrl+d")
	if strings.Contains(h.View(), "plain Aa") {
		t.Fatalf("ctrl+d did not scroll:\n%s", h.View())
	}
	h.Key("ctrl+u")
	if !strings.Contains(h.View(), "plain Aa") {
		t.Fatalf("ctrl+u did not scroll back:\n%s", h.View())
	}
}

func TestLyricsStaleResponseIgnored(t *testing.T) {
	useLyrics(t, syncedHandler)
	h := newHarness(t, 120, 40)
	// Drive the model directly so the first fetch can finish after the track changed.
	cmdOld := h.m.lyricsOnEvent(metaAt("spotify:track:old", 0))
	h.m.lyricsOnEvent(metaAt("spotify:track:new", 0))
	h.Send(cmdOld())
	if strings.Contains(h.View(), "Line") {
		t.Fatalf("stale result shown:\n%s", h.View())
	}
}

func TestLyricsNetworkErrorShowsNoLyrics(t *testing.T) {
	useLyrics(t, func(w http.ResponseWriter, r *http.Request) { http.Error(w, "down", 503) })
	h := newHarness(t, 120, 40)
	h.Emit(metaAt("spotify:track:one", 0))
	if !strings.Contains(h.View(), "no lyrics") {
		t.Fatalf("missing 'no lyrics':\n%s", h.View())
	}
}
