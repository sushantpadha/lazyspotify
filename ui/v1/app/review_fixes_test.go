package app

import (
	"fmt"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

// A filter that is open when the theme changes takes the new colours: the
// screen equals one built fresh under that theme.
func TestFilterRestyledOnThemeChange(t *testing.T) {
	open := func(h *harness) {
		h.Key("P")
		h.Key("f")
		h.typeText("x")
		h.Key("enter") // blur; the filter stays on
	}
	var want string
	t.Run("fresh", func(t *testing.T) { // own cleanups, so the config is restored
		cfg := utils.GetConfig()
		cfg.Theme = utils.ThemeConfig{Name: utils.ThemeGruvbox}
		t.Cleanup(utils.SetConfig(cfg))
		fresh := newHarness(t, 120, 40)
		open(fresh)
		want = fresh.rawView()
	})

	h := newHarness(t, 120, 40)
	t.Cleanup(utils.SetConfig(utils.GetConfig())) // the menu replaces the config
	open(h)
	h.Key(",")
	h.Key("l") // default -> gruvbox
	h.Key("esc")
	if got := h.rawView(); got != want {
		t.Fatalf("filter kept its old style after the theme change:\n%q\n%q", got, want)
	}
}

// Every layout fits the terminal, with the overlays and the lyrics/visualizer
// panes on top.
func TestLayoutsFit80x24(t *testing.T) {
	for _, cas := range []string{utils.CassetteClassic, utils.CassetteMinimal} {
		for _, wd := range []string{utils.PanelNarrow, utils.PanelWide} {
			for _, extra := range []string{"", ",", "Q"} {
				name := fmt.Sprintf("%s_%s_%q", cas, wd, extra)
				t.Run(name, func(t *testing.T) {
					withUI(t, cas, wd)
					h := newHarness(t, 80, 24)
					h.Emit(testSongEvent())
					for i := 0; i < 3; i++ {
						if extra != "" {
							h.Key(extra)
						}
						v := h.View()
						if lipgloss.Height(v) > 24 || lipgloss.Width(v) > 80 {
							t.Fatalf("mode %d: %dx%d\n%s", i, lipgloss.Width(v), lipgloss.Height(v), v)
						}
						if extra != "" {
							h.Key("esc")
						}
						h.Key("P")
					}
				})
			}
		}
	}
}
