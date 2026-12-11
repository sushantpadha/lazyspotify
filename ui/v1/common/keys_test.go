package common

import (
	"testing"

	"charm.land/bubbles/v2/key"
)

func TestFullHelpIncludesMoreInfoWhenPanelOpen(t *testing.T) {
	help := NewAppKeyMap().WithMediaPanelOpen(true).FullHelp()
	if !hasHelpEntry(help, "i", "more info") {
		t.Fatal("expected full help to include i more info when panel is open")
	}
}

func TestZenModeBindingUsesZ(t *testing.T) {
	help := NewAppKeyMap().ZenMode.Help()
	if help.Key != "z" || help.Desc != "zen mode" {
		t.Fatalf("zen mode help = %#v, want key z and desc zen mode", help)
	}
}

func TestFullHelpSwitchesToInfoModeHelp(t *testing.T) {
	help := NewAppKeyMap().WithMediaPanelOpen(true).WithInfoOpen(true).FullHelp()
	if !hasHelpEntry(help, "i/esc/del", "close info") {
		t.Fatal("expected full help to include close info entry")
	}
	if !hasHelpEntry(help, "ctrl+u/d", "scroll info") {
		t.Fatal("expected full help to include scroll info entry")
	}
	if !hasHelpEntry(help, "right/l/]", "next page") {
		t.Fatal("expected full help to include next page with brackets")
	}
	if !hasHelpEntry(help, "left/h/[", "prev page") {
		t.Fatal("expected full help to include prev page with brackets")
	}
}

func hasHelpEntry(rows [][]key.Binding, keyLabel, desc string) bool {
	for _, row := range rows {
		for _, binding := range row {
			help := binding.Help()
			if help.Key == keyLabel && help.Desc == desc {
				return true
			}
		}
	}
	return false
}

func TestHeadlineBindings(t *testing.T) {
	k := NewAppKeyMap()
	for _, tt := range []struct {
		b         key.Binding
		key, desc string
	}{{k.Recent, "R", "recent: tracks/contexts"}, {k.Visualizer, "v", "visualizer"}} {
		if h := tt.b.Help(); h.Key != tt.key || h.Desc != tt.desc || len(tt.b.Keys()) != 1 || tt.b.Keys()[0] != tt.key {
			t.Errorf("binding = %v %#v, want key %q desc %q", tt.b.Keys(), h, tt.key, tt.desc)
		}
	}
}

func TestLaneCKeysAreBound(t *testing.T) {
	k := NewAppKeyMap()
	for _, tt := range []struct {
		name string
		b    key.Binding
		key  string
	}{
		{"AddToQueue", k.AddToQueue, "a"},
		{"OpenQueue", k.OpenQueue, "Q"},
		{"Repeat", k.Repeat, "r"},
		{"Like", k.Like, "L"},
		{"AddToPlaylist", k.AddToPlaylist, "+"},
		{"Output", k.Output, "o"},
	} {
		if keys := tt.b.Keys(); len(keys) != 1 || keys[0] != tt.key {
			t.Errorf("%s keys = %v, want [%s]", tt.name, keys, tt.key)
		}
	}
}

func TestFullHelpListsLaneCKeysPerPanelState(t *testing.T) {
	closed := NewAppKeyMap().FullHelp()
	for _, e := range [][2]string{{"r", "repeat"}, {"L", "like"}, {"+", "add to playlist"}, {"o", "output device"}, {"Q", "queue"}} {
		if !hasHelpEntry(closed, e[0], e[1]) {
			t.Errorf("panel closed: help lacks %v", e)
		}
	}
	if hasHelpEntry(closed, "a", "add to queue") {
		t.Error("panel closed: a does nothing, so help must not list it")
	}
	open := NewAppKeyMap().WithMediaPanelOpen(true).FullHelp()
	for _, e := range [][2]string{{"a", "add to queue"}, {"L", "like"}, {"+", "add to playlist"}, {"Q", "queue"}} {
		if !hasHelpEntry(open, e[0], e[1]) {
			t.Errorf("panel open: help lacks %v", e)
		}
	}
	for _, e := range [][2]string{{"r", "repeat"}, {"o", "output device"}} {
		if hasHelpEntry(open, e[0], e[1]) {
			t.Errorf("panel open: help lists %v, which only works with the panel closed", e)
		}
	}
}
