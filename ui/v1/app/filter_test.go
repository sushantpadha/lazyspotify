package app

import (
	"strings"
	"testing"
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
