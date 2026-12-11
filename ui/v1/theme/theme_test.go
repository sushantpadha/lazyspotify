package theme

import (
	"testing"

	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

func TestEveryKeyHasASlot(t *testing.T) {
	var th Theme
	for _, k := range Keys {
		if th.slot(k) == nil {
			t.Errorf("key %q has no slot", k)
		}
	}
}

func TestBuiltinsSetEveryColour(t *testing.T) {
	for _, name := range utils.ThemeNames() {
		th := Builtin(name)
		if th.Name != name {
			t.Errorf("Builtin(%q).Name = %q", name, th.Name)
		}
		for _, k := range Keys {
			if *th.slot(k) == nil {
				t.Errorf("%s: %s unset", name, k)
			}
		}
	}
}

func TestUnknownNameIsDefault(t *testing.T) {
	if got := Builtin("nope"); got != Default() {
		t.Fatalf("Builtin(nope) = %+v", got)
	}
}

func TestFromConfigOverrides(t *testing.T) {
	th := FromConfig(utils.ThemeConfig{Name: utils.ThemeMono, Colors: map[string]string{"accent": "#112233", "bogus": "#445566"}})
	if th.Accent != lipgloss.Color("#112233") {
		t.Fatalf("accent = %v", th.Accent)
	}
	if th.Muted != Mono().Muted {
		t.Fatalf("muted changed: %v", th.Muted)
	}
}

func TestCurrentFollowsConfig(t *testing.T) {
	cfg := utils.GetConfig()
	cfg.Theme = utils.ThemeConfig{Name: utils.ThemeGruvbox}
	t.Cleanup(utils.SetConfig(cfg))
	if Current().Name != utils.ThemeGruvbox {
		t.Fatalf("Current().Name = %q", Current().Name)
	}
}

func TestCurrentCachedAndInvalidatedBySetConfig(t *testing.T) {
	if Current() != Current() || cached == nil {
		t.Fatal("Current not cached")
	}
	first := cached
	Current()
	if cached != first {
		t.Fatal("cache rebuilt without SetConfig")
	}
	cfg := utils.GetConfig()
	cfg.Theme = utils.ThemeConfig{Name: utils.ThemeGruvbox}
	restore := utils.SetConfig(cfg)
	if Current().Name != utils.ThemeGruvbox {
		t.Fatal("SetConfig did not invalidate")
	}
	restore()
	if Current().Name == utils.ThemeGruvbox {
		t.Fatal("restore did not invalidate")
	}
}

func TestThemedFlag(t *testing.T) {
	if FromConfig(utils.ThemeConfig{Name: utils.ThemeDefault}).Themed {
		t.Fatal("default must not be themed")
	}
	if !FromConfig(utils.ThemeConfig{Name: utils.ThemeMono}).Themed {
		t.Fatal("mono must be themed")
	}
	if !FromConfig(utils.ThemeConfig{Name: utils.ThemeDefault, Colors: map[string]string{"accent": "#112233"}}).Themed {
		t.Fatal("default with overrides must be themed")
	}
}

func TestStyleListOnlyForThemedThemes(t *testing.T) {
	base := list.New(nil, list.NewDefaultDelegate(), 0, 0).Styles
	def := base
	FromConfig(utils.ThemeConfig{Name: utils.ThemeDefault}).StyleList(&def)
	if def.PaginationStyle.GetForeground() != base.PaginationStyle.GetForeground() || def.StatusBar.GetForeground() != base.StatusBar.GetForeground() {
		t.Fatal("default theme changed list chrome")
	}
	g := base
	th := FromConfig(utils.ThemeConfig{Name: utils.ThemeGruvbox})
	th.StyleList(&g)
	if g.ActivePaginationDot.GetForeground() != th.Accent || g.StatusBar.GetForeground() != th.Muted || g.Title.GetBackground() != th.AccentDim {
		t.Fatal("gruvbox list chrome not themed")
	}
}
