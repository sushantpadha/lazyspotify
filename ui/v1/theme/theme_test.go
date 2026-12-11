package theme

import (
	"testing"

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
