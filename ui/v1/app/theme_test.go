package app

import (
	"strings"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

// rawView returns the rendered screen with its ANSI escapes, so colour
// changes show up in a golden (View strips them).
func (h *harness) rawView() string {
	return h.m.View().Content
}

// themeScenes cover every themed surface: player and cassette, the media
// panel and list (with the filter line), an overlay, the visualizer and lyrics.
var themeScenes = []struct {
	name  string
	setup func(t *testing.T)
	drive func(h *harness)
}{
	{name: "main", drive: func(h *harness) { h.Emit(testSongEvent()) }},
	{name: "panel", drive: func(h *harness) {
		h.Emit(testSongEvent())
		h.Key("P")
		h.Key("f")
		h.typeText("1")
	}},
	{name: "overlay", drive: func(h *harness) {
		h.Emit(testSongEvent())
		h.m.openOverlay(testOverlay())
		h.Key("down")
	}},
	{name: "visualizer", setup: useFakeCava, drive: func(h *harness) {
		h.Emit(testSongEvent())
		h.Emit(playing())
		h.Frame()
	}},
	{name: "lyrics", setup: func(t *testing.T) { useLyrics(t, syncedHandler) }, drive: func(h *harness) {
		h.Emit(metaAt("spotify:track:one", 42000))
	}},
}

// TestDefaultThemeANSIUnchanged pins the raw bytes (colours included) of the
// default theme, so the theme refactor cannot drift from the original colours.
func TestDefaultThemeANSIUnchanged(t *testing.T) {
	for _, sc := range themeScenes {
		t.Run(sc.name, func(t *testing.T) {
			if sc.setup != nil {
				sc.setup(t)
			}
			h := newHarness(t, 120, 40)
			sc.drive(h)
			assertGolden(t, "theme_default_"+sc.name+"_120x40.ansi", h.rawView())
		})
	}
}

// TestBuiltinThemeGoldens renders the main screen under each non-default
// built-in theme, raw ANSI included, so a palette change is visible in review.
func TestBuiltinThemeGoldens(t *testing.T) {
	for _, name := range []string{utils.ThemeGruvbox, utils.ThemeMono} {
		t.Run(name, func(t *testing.T) {
			cfg := utils.GetConfig()
			cfg.Theme = utils.ThemeConfig{Name: name}
			t.Cleanup(utils.SetConfig(cfg))
			h := newHarness(t, 120, 40)
			h.Emit(testSongEvent())
			assertGolden(t, "theme_"+name+"_main_120x40.ansi", h.rawView())
		})
	}
}

// TestThemeColourOverride checks a theme.colors override reaches the screen.
func TestThemeColourOverride(t *testing.T) {
	cfg := utils.GetConfig()
	cfg.Theme = utils.ThemeConfig{Name: utils.ThemeMono, Colors: map[string]string{"accent": "#123456"}}
	t.Cleanup(utils.SetConfig(cfg))
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	// #123456 = 18;52;86 as a truecolor foreground.
	if !strings.Contains(h.rawView(), "38;2;18;52;86") {
		t.Fatal("accent override not rendered")
	}
}

// TestThemedHelpAndBorder checks a non-default theme reaches the help bar and
// the media panel border, which bubbles/terminal defaults would leave grey.
func TestThemedHelpAndBorder(t *testing.T) {
	cfg := utils.GetConfig()
	cfg.Theme = utils.ThemeConfig{Name: utils.ThemeGruvbox}
	t.Cleanup(utils.SetConfig(cfg))
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Key("P")
	assertGolden(t, "theme_gruvbox_panel_120x40.ansi", h.rawView())
	raw := h.rawView()
	if strings.Contains(raw, "38;2;98;98;98") {
		t.Fatal("help bar still uses bubbles default grey")
	}
	if !strings.Contains(raw, "38;2;146;131;116") { // gruvbox muted #928374
		t.Fatal("muted colour missing (help/border)")
	}
}
