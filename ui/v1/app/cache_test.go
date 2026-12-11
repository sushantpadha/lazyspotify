package app

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/cache"
	"github.com/dubeyKartikay/lazyspotify/core/settings"
	"github.com/dubeyKartikay/lazyspotify/core/state"
)

// cacheInUse is set by useCache; otherwise the harness turns the cache off so
// tests that count Web API calls see every request.
var cacheInUse bool

func useCache(t *testing.T) {
	t.Helper()
	cacheInUse = true
	t.Cleanup(func() { cacheInUse = false })
}

// Refresh delivers the next "page refreshed" message to Update.
func (h *harness) Refresh() {
	h.t.Helper()
	select {
	case msg := <-h.refreshes:
		h.Send(msg)
	case <-time.After(cmdTimeout):
		h.t.Fatal("no page refresh arrived")
	}
}

func cacheFiles(t *testing.T, kind cache.Kind) []string {
	t.Helper()
	dir, err := state.Dir()
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "cache", string(kind)+"-*"))
	return files
}

func TestSecondLaunchWithinTTLMakesNoWebAPICalls(t *testing.T) {
	useCache(t)
	dir := t.TempDir()
	h := newHarnessIn(t, dir, 120, 40)
	h.Key("P")
	h.Key("tab") // saved tracks
	if webPaths(h, "/me/playlists") == 0 || webPaths(h, "/me/tracks") == 0 {
		t.Fatalf("first launch made no calls: %+v", h.web.Requests())
	}

	h2 := newHarnessIn(t, dir, 120, 40)
	h2.Key("P")
	if v := h2.View(); !strings.Contains(v, "Playlist 02") {
		t.Fatalf("playlists not shown from the cache:\n%s", v)
	}
	h2.Key("tab")
	if v := h2.View(); !strings.Contains(v, "Track 02") {
		t.Fatalf("tracks not shown from the cache:\n%s", v)
	}
	if n := len(h2.web.Requests()); n != 0 {
		t.Fatalf("second launch made %d Web API calls: %+v", n, h2.web.Requests())
	}
}

// servePlaylists serves names with the real endpoint's paging; the slice is read per request.
func servePlaylists(h *harness, names func() []string) {
	var mu sync.Mutex
	h.web.Handle("GET /me/playlists", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		all := names()
		offset := 0
		fmt.Sscan(r.URL.Query().Get("offset"), &offset)
		end := min(offset+10, len(all))
		var items []string
		for i, n := range all[min(offset, end):end] {
			id := fmt.Sprintf("p%d", offset+i)
			items = append(items, fmt.Sprintf(`{"id":%q,"uri":"spotify:playlist:%s","name":%q,"snapshot_id":"s"}`, id, n, n))
		}
		fmt.Fprintf(w, `{"items":[%s],"offset":%d,"limit":10,"total":%d}`, strings.Join(items, ","), offset, len(all))
	})
}

func numbered(prefix string, from, to int) (out []string) {
	for i := from; i <= to; i++ {
		out = append(out, fmt.Sprintf("%s %02d", prefix, i))
	}
	return out
}

func TestStaleRefreshKeepsCursorOnSameRow(t *testing.T) {
	useCache(t)
	list := numbered("Mix", 1, 25)
	clk := &fakeClock{t: recentT0}
	// The app loads the playlists at startup, so the fake list and clock go in first.
	h := newHarnessWith(t, t.TempDir(), 120, 40, func(h *harness) {
		h.m.now = clk.now
		servePlaylists(h, func() []string { return list })
	})

	h.Key("P")
	h.Key("]") // page 2 (a cache miss, so a live call) ...
	clk.t = clk.t.Add(7 * time.Hour)
	list = append([]string{"Brand New"}, list...) // ... then the server changes
	h.Key("[")                                    // page 1 comes from the cache, stale
	h.Key("down")
	h.Key("down")
	before := h.View()
	if strings.Contains(before, "Brand New") || !strings.Contains(before, "Mix 01") {
		t.Fatalf("stale page should show the cached rows:\n%s", before)
	}
	assertGolden(t, "cache_stale_before", before)

	h.Refresh()
	after := h.View()
	if !strings.Contains(after, "Brand New") {
		t.Fatalf("refreshed rows not shown:\n%s", after)
	}
	assertGolden(t, "cache_stale_after", after)
	if e, _, ok := h.m.mediaCenter.Selection(); !ok || e.Name != "Mix 03" {
		t.Fatalf("cursor moved to %+v, want Mix 03", e)
	}
	// page 1 at startup, page 2, and exactly one background refetch of page 1
	if n := webPaths(h, "/me/playlists"); n != 3 {
		t.Fatalf("/me/playlists calls = %d, want 3", n)
	}
}

func TestRefreshKeepsIndexWhenRowIsGone(t *testing.T) {
	useCache(t)
	list := numbered("Mix", 1, 25)
	clk := &fakeClock{t: recentT0}
	// The app loads the playlists at startup, so the fake list and clock go in first.
	h := newHarnessWith(t, t.TempDir(), 120, 40, func(h *harness) {
		h.m.now = clk.now
		servePlaylists(h, func() []string { return list })
	})

	h.Key("P")
	h.Key("]")
	clk.t = clk.t.Add(7 * time.Hour)
	list = append(append([]string{}, list[:2]...), list[3:]...) // Mix 03 deleted
	h.Key("[")
	h.Key("down")
	h.Key("down")
	h.Refresh()
	if e, _, ok := h.m.mediaCenter.Selection(); !ok || e.Name != "Mix 04" {
		t.Fatalf("cursor on %+v, want the same index (Mix 04)", e)
	}
}

func TestRefreshOfAnotherPageLeavesListAlone(t *testing.T) {
	useCache(t)
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("]")
	before := h.View()
	// a refresh for page 1 arrives while page 2 is shown
	h.Send(pageRefreshedMsg(cache.Refreshed{Kind: cache.Playlists, Offset: 0}))
	if after := h.View(); after != before {
		t.Fatalf("view changed:\n%s\n---\n%s", before, after)
	}
}

func TestLikeInvalidatesSavedTracks(t *testing.T) {
	useCache(t)
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("tab")
	if len(cacheFiles(t, cache.SavedTracks)) == 0 {
		t.Fatal("saved tracks not cached")
	}
	if len(cacheFiles(t, cache.Playlists)) == 0 {
		t.Fatal("playlists not cached")
	}
	h.Key("L")
	if n := len(cacheFiles(t, cache.SavedTracks)); n != 0 {
		t.Fatalf("%d saved-track pages survived a like", n)
	}
	if len(cacheFiles(t, cache.Playlists)) == 0 {
		t.Fatal("a like dropped the playlist cache")
	}
}

func TestClearCacheRow(t *testing.T) {
	useCache(t)
	h := newHarness(t, 120, 40)
	h.Key("P")
	if len(cacheFiles(t, cache.Playlists)) == 0 {
		t.Fatal("playlists not cached")
	}
	var run func() string
	for _, a := range settings.Actions() {
		if a.ID == "clear-cache" {
			run = a.Run
		}
	}
	if run == nil {
		t.Fatal("Clear cache row not registered")
	}
	run()
	dir, _ := state.Dir()
	if _, err := os.Stat(filepath.Join(dir, "cache")); err == nil {
		t.Fatal("cache dir survived Clear cache")
	}
}
