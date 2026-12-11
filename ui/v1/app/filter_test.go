package app

import (
	"os"
	"strings"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

func (h *harness) typeText(s string) {
	h.t.Helper()
	for _, r := range s {
		h.Key(string(r))
	}
}

func webPaths(h *harness, path string) (n int) {
	for _, r := range h.web.Requests() {
		if r.Path == path {
			n++
		}
	}
	return n
}

func TestFilterNarrowsAllPagesAndEscRestores(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("P")
	full := h.View()
	if strings.Contains(full, "Playlist 11") {
		t.Fatalf("page 1 should not show Playlist 11:\n%s", full)
	}
	before := webPaths(h, "/me/playlists")

	h.Key("f")
	// page 1 again plus page 2: every page is fetched before filtering
	if got := webPaths(h, "/me/playlists") - before; got != 2 {
		t.Fatalf("fetched %d playlist pages for the filter, want 2", got)
	}
	h.typeText("11")
	v := h.View()
	if !strings.Contains(v, "Filter: 11") || !strings.Contains(v, "Playlist 11") || strings.Contains(v, "Playlist 02") {
		t.Fatalf("filter view wrong:\n%s", v)
	}
	assertGolden(t, "filter_playlists_120x40", v)

	h.Key("esc")
	v = h.View()
	if strings.Contains(v, "Filter:") || !strings.Contains(v, "Playlist 02") || strings.Contains(v, "Playlist 11") {
		t.Fatalf("esc should restore page 1:\n%s", v)
	}
}

func TestFilterEnterKeepsFilterAndPlaysSelection(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("tab")
	h.Key("f")
	h.typeText("07")
	h.daemon.Reset()
	h.Key("enter")
	if reqs := h.daemon.Requests(); len(reqs) == 0 {
		t.Fatal("enter should play the selected filtered track")
	}
	h.Key("P") // playing closed the panel; reopen it
	v := h.View()
	if !strings.Contains(v, "Filter: 07") || !strings.Contains(v, "Track 07") {
		t.Fatalf("filter should stay after enter:\n%s", v)
	}
	h.Key("z") // not typing any more: a global key again
	if !h.m.mediaCenter.IsZenMode() {
		t.Fatal("z should toggle zen once the filter input is blurred")
	}
}

func TestFilterTypingDoesNotTriggerShortcuts(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("f")
	h.typeText("zP")
	if h.m.mediaCenter.IsZenMode() || !h.m.mediaCenter.IsOpen() {
		t.Fatal("typing in the filter must not trigger zen or toggle the panel")
	}
}

func TestSearchStillUsesWebSearch(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("/")
	h.typeText("x")
	h.Key("enter")
	if webPaths(h, "/search") == 0 {
		t.Fatal("/ search should call the Web API search")
	}
}

func TestEscThenFilterDoesNotRefetchOrDuplicate(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("f")
	h.Key("esc")
	n := webPaths(h, "/me/playlists")
	h.Key("f")
	if got := webPaths(h, "/me/playlists"); got != n {
		t.Fatalf("second filter fetched %d more pages, want none", got-n)
	}
	h.typeText("Playlist 1")
	v := h.View()
	if c := strings.Count(v, "Playlist 11"); c != 1 {
		t.Fatalf("Playlist 11 shown %d times:\n%s", c, v)
	}
}

func TestQuestionMarkTypesInFilterAndSearch(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("f")
	h.typeText("a?")
	if h.m.help.ShowAll {
		t.Fatal("? toggled help while typing in the filter")
	}
	if !strings.Contains(h.View(), "Filter: a?") {
		t.Fatalf("? not typed:\n%s", h.View())
	}
	h.Key("esc")
	h.Key("/")
	h.Key("?")
	if h.m.help.ShowAll {
		t.Fatal("? toggled help while typing in search")
	}
	h.Key("esc")
	h.Key("?")
	if !h.m.help.ShowAll {
		t.Fatal("? should toggle help when not typing")
	}
}

func TestHarnessIsolatesNowPlayingAndHooks(t *testing.T) {
	h := newHarness(t, 80, 24)
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if !strings.HasPrefix(dir, os.TempDir()) {
		t.Fatalf("XDG_RUNTIME_DIR = %q, want a temp dir", dir)
	}
	if utils.GetConfig().Hooks.OnTrackChange != nil {
		t.Fatal("the user's hook is configured in tests")
	}
	_ = h
}

// Lane C feature keys (a, L, +, Q) must type into the list filter, not fire.
func TestFilterTypingDoesNotTriggerFeatureKeys(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Key("P")
	h.Key("tab") // Tracks
	h.daemon.Reset()
	h.Key("f")
	for _, k := range []string{"a", "L", "+", "Q"} {
		h.Key(k)
	}
	for _, path := range []string{"/player/add_to_queue", "/library/liked", "/library/playlists"} {
		if reqs := queueReqs(h, path); len(reqs) != 0 {
			t.Fatalf("%s fired while typing in filter: %+v", path, reqs)
		}
	}
	if h.m.overlay != nil {
		t.Fatalf("overlay opened while typing in filter")
	}
}
