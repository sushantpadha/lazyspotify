package medialist

import (
	tea "charm.land/bubbletea/v2"
	"slices"
	"testing"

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
		{"mnl", []string{"Dark Side of the Moon", "Mono Online"}},                                // matches via the description too
		{"pink", []string{"Dark Side of the Moon"}},                                              // matches the description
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
