package medialist

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/core/textutil"

	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
)

func names(es []common.Entity) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Name)
	}
	return out
}

func TestRankEntities(t *testing.T) {
	src := []common.Entity{
		{Name: "Dark Side of the Moon", Desc: "Pink Floyd"},
		{Name: "Moon River"},
		{Name: "Harvest Moon"},
		{Name: "Mono Online"},
		{Name: "Abbey Road"},
	}
	tests := []struct {
		query string
		want  []string
	}{
		{"", []string{"Dark Side of the Moon", "Moon River", "Harvest Moon", "Mono Online", "Abbey Road"}},
		{"MOON", []string{"Moon River", "Harvest Moon", "Dark Side of the Moon", "Mono Online"}}, // substrings by position, then subsequence
		{"mnl", []string{"Mono Online"}},            // names match as subsequence; the description does not
		{"pink", []string{"Dark Side of the Moon"}}, // the description matches as a substring
		{"pnk", nil},
		{"zzz", nil},
	}
	for _, tt := range tests {
		if got := names(rankEntities(tt.query, src)); !slices.Equal(got, tt.want) {
			t.Errorf("rank(%q) = %v, want %v", tt.query, got, tt.want)
		}
	}
}

func TestSubsequenceRanksAfterSubstring(t *testing.T) {
	src := []common.Entity{{Name: "m o o n"}, {Name: "the moon"}}
	if got := names(rankEntities("moon", src)); !slices.Equal(got, []string{"the moon", "m o o n"}) {
		t.Fatalf("got %v", got)
	}
}

func TestClearFilterRestoresFullListAndCursor(t *testing.T) {
	m := NewModel(common.Playlists)
	m.SetSize(80, 30)
	var es []common.Entity
	for _, n := range []string{"alpha", "beta", "gamma", "delta"} {
		es = append(es, common.Entity{ID: n, Name: n})
	}
	m.SetContent(es, common.Playlists)
	m.list.Select(2) // gamma

	m.BeginFilter()
	m.FilterKey(keyText("a"))
	m.FilterKey(keyText("m"))
	if e, _ := m.SelectedEntity(); e.ID != "gamma" || len(m.list.Items()) != 1 {
		t.Fatalf("filtered to %d items, selected %q; want gamma only", len(m.list.Items()), e.ID)
	}
	m.ClearFilter()
	if e, _ := m.SelectedEntity(); e.ID != "gamma" || len(m.list.Items()) != 4 {
		t.Fatalf("after clear: %d items, selected %q; want 4 and gamma", len(m.list.Items()), e.ID)
	}
	if m.FilterActive() {
		t.Fatal("filter still active")
	}
}

func keyText(s string) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: []rune(s)[0], Text: s})
}

// twoPages returns a list showing page 1 of 2 (ids p00..p09), plus page 2 (ids p10..p19).
func twoPages(t *testing.T) (m Model, page1, page2 []common.Entity) {
	t.Helper()
	m = NewModel(common.Playlists)
	m.SetSize(80, 30)
	for i := range 20 {
		e := common.Entity{ID: fmt.Sprintf("p%02d", i), Name: fmt.Sprintf("Playlist %02d", i)}
		if i < 10 {
			page1 = append(page1, e)
		} else {
			page2 = append(page2, e)
		}
	}
	req := common.MediaRequest{Kind: common.GetUserPlaylists, PanelKind: common.Playlists, Page: 1}
	info := common.PaginationInfo{CurrentPage: 1, TotalPages: 2, TotalItems: 20, HasNext: true, NextCursor: "10"}
	m.SetContent(page1, common.Playlists)
	m.ApplyPagination(info, req)
	return m, page1, page2
}

var (
	firstPage = common.PaginationInfo{CurrentPage: 1, TotalPages: 2, TotalItems: 20, HasNext: true, NextCursor: "10"}
	lastPage  = common.PaginationInfo{CurrentPage: 2, TotalPages: 2, TotalItems: 20}
)

func TestStaleFilterPagesAreDropped(t *testing.T) {
	m, page1, page2 := twoPages(t)
	m.BeginFilter()
	old := m.FullLoadRequest()
	m.ClearFilter() // esc while "Loading all..."
	m.BeginFilter()
	if !m.NeedsFullLoad() {
		t.Fatal("second filter should fetch again")
	}
	cur := m.FullLoadRequest()

	if _, more := m.AddFilterPage(page1, firstPage, old); more || len(m.filter.acc) != 0 {
		t.Fatal("a page of the cancelled run was accepted")
	}
	if _, more := m.AddFilterPage(page1, firstPage, cur); !more {
		t.Fatal("current run's first page should ask for the next")
	}
	if _, more := m.AddFilterPage(page2, lastPage, cur); more {
		t.Fatal("last page should end the run")
	}
	if got := len(m.list.Items()); got != 20 {
		t.Fatalf("%d rows, want 20 without duplicates", got)
	}
	if m.filter.loading {
		t.Fatal("still loading after the last page")
	}
}

func TestFilterWhileLoadingFiltersRowsSoFar(t *testing.T) {
	m, page1, page2 := twoPages(t)
	m.BeginFilter()
	req := m.FullLoadRequest()
	m.FilterKey(keyText("3"))
	if e, ok := m.SelectedEntity(); !ok || e.ID != "p03" {
		t.Fatalf("selected %v %v, want p03 while loading", e, ok)
	}
	m.AddFilterPage(page1, firstPage, req)
	m.AddFilterPage(page2, lastPage, req)
	if got := names(entitiesOf(&m)); !slices.Equal(got, []string{"Playlist 03", "Playlist 13"}) {
		t.Fatalf("rows %v", got)
	}
	if e, _ := m.SelectedEntity(); e.ID != "p03" {
		t.Fatalf("cursor moved to %q when pages arrived", e.ID)
	}
}

func entitiesOf(m *Model) []common.Entity {
	var out []common.Entity
	for _, it := range m.list.Items() {
		out = append(out, it.(listItem).entity)
	}
	return out
}

func TestNoFullLoadForSearchResults(t *testing.T) {
	m := NewModel(common.Playlists)
	m.ApplyPagination(firstPage, common.MediaRequest{Kind: common.SearchPlaylists, PanelKind: common.Playlists, Page: 1, Query: "x"})
	m.BeginFilter()
	if m.NeedsFullLoad() {
		t.Fatal("search results must not be fetched in full")
	}
}

func TestEscThenFilterReusesLoadedPages(t *testing.T) {
	m, page1, page2 := twoPages(t)
	m.BeginFilter()
	req := m.FullLoadRequest()
	m.AddFilterPage(page1, firstPage, req)
	m.AddFilterPage(page2, lastPage, req)
	m.ClearFilter()
	m.BeginFilter()
	if m.NeedsFullLoad() {
		t.Fatal("pages were fetched already")
	}
	m.FilterKey(keyText("1"))
	m.FilterKey(keyText("7"))
	if got := names(entitiesOf(&m)); !slices.Equal(got, []string{"Playlist 17"}) {
		t.Fatalf("rows %v, want page 2's row", got)
	}
}

func TestFilterLoadFailedKeepsRows(t *testing.T) {
	m, page1, _ := twoPages(t)
	m.BeginFilter()
	req := m.FullLoadRequest()
	m.AddFilterPage(page1, firstPage, req)
	m.FilterLoadFailed(req)
	if m.filter.loading || strings.Contains(m.View(), "Loading all") {
		t.Fatal("loading text stuck after an error")
	}
	if len(m.list.Items()) != 10 {
		t.Fatalf("%d rows, want the 10 that arrived", len(m.list.Items()))
	}
}

func TestClearFilterSelectsHighlightedRow(t *testing.T) {
	m, page1, _ := twoPages(t)
	m.list.Select(1)
	m.BeginFilter()
	m.FilterKey(keyText("0"))
	m.FilterKey(keyText("7")) // only Playlist 07
	_ = page1
	m.ClearFilter()
	if e, _ := m.SelectedEntity(); e.ID != "p07" {
		t.Fatalf("selected %q after esc, want the highlighted p07", e.ID)
	}
	// highlighted row not on this page: fall back to the pre-filter item
	m.list.Select(4)
	m.BeginFilter()
	m.filter.src = append(slices.Clone(m.filter.src), common.Entity{ID: "far", Name: "Far away"})
	m.FilterKey(keyText("f"))
	m.FilterKey(keyText("a"))
	m.FilterKey(keyText("r"))
	m.ClearFilter()
	if e, _ := m.SelectedEntity(); e.ID != "p04" {
		t.Fatalf("selected %q, want the pre-filter p04", e.ID)
	}
}

func TestFilterLineFitsWidth(t *testing.T) {
	m, _, _ := twoPages(t)
	for _, w := range []int{20, 30, 80} {
		m.SetSize(w, 20)
		m.BeginFilter()
		m.FullLoadRequest()
		for _, r := range strings.Repeat("long query ", 8) {
			m.FilterKey(keyText(string(r)))
		}
		for _, focused := range []bool{true, false} {
			if !focused {
				m.BlurFilter()
			}
			if got := textutil.Width(m.filterView()); got > w-4 {
				t.Errorf("width %d focused=%v: filter line is %d cells, list is %d", w, focused, got, w-4)
			}
		}
		m.filter = filterState{}
	}
}
