package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/core/ticker"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

func withUI(t *testing.T, cassette, width string) {
	t.Helper()
	cfg := utils.GetConfig()
	cfg.UI = utils.UIConfig{Cassette: cassette, PanelWidth: width}
	t.Cleanup(utils.SetConfig(cfg))
}

func TestMinimalCassetteGolden(t *testing.T) {
	withUI(t, utils.CassetteMinimal, utils.PanelMedium)
	for _, sz := range [][2]int{{80, 24}, {160, 48}} {
		h := newHarness(t, sz[0], sz[1])
		h.Emit(testSongEvent())
		h.Key("P")
		v := h.View()
		if strings.Contains(v, "LAZYSPOTIFY") {
			t.Fatal("classic cassette still drawn")
		}
		assertGolden(t, fmt.Sprintf("cassette_minimal_%dx%d", sz[0], sz[1]), v)
	}
}

func TestMinimalCassetteReelsSpin(t *testing.T) {
	withUI(t, utils.CassetteMinimal, utils.PanelMedium)
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Emit(playing())
	before := h.View()
	h.Send(ticker.TickFastMsg{})
	if after := h.View(); after == before {
		t.Fatal("reels did not change on a frame")
	}
}

func TestPanelWidthGoldens(t *testing.T) {
	for _, w := range utils.PanelWidths {
		for _, sz := range [][2]int{{80, 24}, {160, 48}} {
			t.Run(fmt.Sprintf("%s_%dx%d", w, sz[0], sz[1]), func(t *testing.T) {
				withUI(t, utils.CassetteClassic, w)
				h := newHarness(t, sz[0], sz[1])
				h.Emit(testSongEvent())
				h.Key("P")
				assertGolden(t, fmt.Sprintf("panel_%s_%dx%d", w, sz[0], sz[1]), h.View())
			})
		}
	}
}

// The menu rows change the style and the width live.
func TestSettingsMenuAppliesCassetteAndPanelWidth(t *testing.T) {
	h := newHarness(t, 160, 48)
	h.Emit(testSongEvent())
	h.Key("P")
	narrow := h.View()
	h.Key(",")
	for range 3 { // lyrics, visualizer, cassette
		h.Key("down")
	}
	h.Key("l")
	if got := utils.GetConfig().UI.Cassette; got != utils.CassetteMinimal {
		t.Fatalf("cassette = %q", got)
	}
	h.Key("down")
	h.Key("l")
	if got := utils.GetConfig().UI.PanelWidth; got != utils.PanelWide {
		t.Fatalf("panel_width = %q", got)
	}
	h.Key("esc")
	if v := h.View(); strings.Contains(v, "LAZYSPOTIFY") || v == narrow {
		t.Fatalf("view did not follow the settings:\n%s", v)
	}
}

func TestMonoPanelChromeGolden(t *testing.T) {
	cfg := utils.GetConfig()
	cfg.Theme = utils.ThemeConfig{Name: utils.ThemeMono}
	t.Cleanup(utils.SetConfig(cfg))
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Key("P")
	assertGolden(t, "theme_mono_panel_120x40.ansi", h.rawView())
}
