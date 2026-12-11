package medialist

import (
	"strings"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/core/utils"

	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
)

func TestNewModelDisablesListQuitKeybindings(t *testing.T) {
	model := NewModel(common.Playlists)

	if model.list.KeyMap.Quit.Enabled() {
		t.Fatal("expected list quit keybinding to be disabled")
	}
	if model.list.KeyMap.ForceQuit.Enabled() {
		t.Fatal("expected list force-quit keybinding to be disabled")
	}
}

func TestListTitleThemed(t *testing.T) {
	render := func(name string) string {
		cfg := utils.GetConfig()
		cfg.Theme = utils.ThemeConfig{Name: name}
		defer utils.SetConfig(cfg)()
		m := NewModel(common.Playlists)
		return m.list.Styles.Title.Render("x")
	}
	def := render(utils.ThemeDefault)
	if !strings.Contains(def, "48;5;62") {
		t.Fatalf("default title lost its purple bg: %q", def)
	}
	for _, name := range []string{utils.ThemeGruvbox, utils.ThemeMono} {
		if got := render(name); strings.Contains(got, "48;5;62") || got == def {
			t.Errorf("%s title still default: %q", name, got)
		}
	}
}
