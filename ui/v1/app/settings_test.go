package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/core/settings"
	"github.com/dubeyKartikay/lazyspotify/core/state"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

func readConfigYML(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(utils.ConfigPath())
	if err != nil {
		t.Fatalf("config.yml not written: %v", err)
	}
	return string(b)
}

func TestSettingsOpenAndClose(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Key(",")
	assertGolden(t, "settings_overlay", h.View())
	h.Key("esc")
	if strings.Contains(h.View(), "Settings") {
		t.Fatalf("menu still open after esc:\n%s", h.View())
	}
}

func TestSettingsNotOpenedWhileTyping(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("/")
	h.typeText("a,b")
	if strings.Contains(h.View(), "Settings") {
		t.Fatalf("menu opened from the search input:\n%s", h.View())
	}
	if !strings.Contains(h.View(), "a,b") {
		t.Fatalf("comma not typed into search:\n%s", h.View())
	}
	h.Key("esc")
	h.Key("f") // list filter
	h.typeText(",")
	if strings.Contains(h.View(), "Settings") {
		t.Fatalf("menu opened from the filter:\n%s", h.View())
	}
}

func TestSettingsRowKinds(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key(",")
	h.Key("down") // lyrics
	h.Key("down") // visualizer
	h.Key("down") // cassette
	h.Key("down") // panel width
	h.Key("down") // resume
	h.Key("down") // history
	if !utils.GetConfig().History.Enabled {
		t.Fatal("history should start on")
	}
	h.Key("enter") // bool toggles
	if utils.GetConfig().History.Enabled {
		t.Fatal("enter did not toggle history")
	}
	h.Key("down") // seek step
	h.Key("l")
	h.Key("right")
	h.Key("h")
	if got := utils.GetConfig().Librespot.SeekStepMs; got != 6000 {
		t.Fatalf("seek step = %d, want 6000", got)
	}
	h.Key("down") // volume step
	h.Key("space")
	if got := utils.GetConfig().Librespot.VolumeStep; got != 25 {
		t.Fatalf("volume step = %d, want 25", got)
	}
	if !strings.Contains(h.View(), "‹ 25 ›") || !strings.Contains(h.View(), "off") {
		t.Fatalf("menu did not re-render:\n%s", h.View())
	}
	yml := readConfigYML(t)
	for _, want := range []string{"history:\n  enabled: false", "seek-step-ms: 6000", "volume-step: 25"} {
		if !strings.Contains(yml, want) {
			t.Fatalf("config.yml missing %q:\n%s", want, yml)
		}
	}
}

func TestSettingsStepsApplyToTransport(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Key(",")
	for range 8 {
		h.Key("down")
	}
	h.Key("l") // volume step 20 -> 25
	h.Key("esc")
	if got := utils.GetConfig().Librespot.VolumeStep; got != 25 {
		t.Fatalf("volume step = %d", got)
	}
}

func TestSettingsThemeAppliesLive(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Key("P") // panel open: lists and search get restyled too
	before := h.rawView()
	h.Key(",")
	h.Key("l") // theme: default -> gruvbox
	h.Key("esc")
	assertGolden(t, "settings_theme_gruvbox_120x40.ansi", h.rawView())
	if h.rawView() == before {
		t.Fatal("screen did not change")
	}
	h.Key(",")
	h.Key("h") // back to default: byte-identical to before
	h.Key("esc")
	if h.rawView() != before {
		t.Fatal("default theme not restored after switching back")
	}
	if !strings.Contains(readConfigYML(t), "name: default") {
		t.Fatalf("theme not saved:\n%s", readConfigYML(t))
	}
}

func TestSettingsKeepComments(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config", "lazyspotify", "config.yml")
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte("# mine\nauth:\n  client_id: abc\nhistory:\n  enabled: true # why not\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := newHarnessIn(t, dir, 120, 40)
	h.Key(",")
	for range 6 {
		h.Key("down")
	}
	h.Key("enter") // history off
	assertGolden(t, "settings_config_yml", readConfigYML(t))
}

func TestSettingsResetAll(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key(",")
	h.Key("l") // theme gruvbox
	h.Key("down")
	h.Key("enter") // lyrics on
	if !utils.GetConfig().Lyrics.Enabled {
		t.Fatal("lyrics not on")
	}
	for range 9 {
		h.Key("down")
	}
	h.Key("enter") // reset row asks
	if !strings.Contains(h.View(), "Reset all settings to defaults? y/n") {
		t.Fatalf("no confirm:\n%s", h.View())
	}
	h.Key("n")
	if utils.GetConfig().Theme.Name != "gruvbox" {
		t.Fatal("n reset anyway")
	}
	h.Key("enter")
	h.Key("y")
	cfg := utils.GetConfig()
	if cfg.Theme.Name != "default" || cfg.Lyrics.Enabled {
		t.Fatalf("not reset: %+v", cfg)
	}
	if yml := readConfigYML(t); strings.Contains(yml, "name:") || strings.Contains(yml, "enabled:") {
		t.Fatalf("keys still in config.yml:\n%s", yml)
	}
}

func TestSettingsActionRowHook(t *testing.T) {
	ran := false
	settings.ResetActions() // the app adds its own rows (Clear cache) after this test's
	settings.RegisterAction(settings.Action{ID: "test", Label: "Run test action", Run: func() string { ran = true; return "done" }})
	t.Cleanup(settings.ResetActions)
	h := newHarness(t, 120, 40)
	h.Key(",")
	for range 9 {
		h.Key("down")
	}
	if !strings.Contains(h.View(), "Run test action") {
		t.Fatalf("action row missing:\n%s", h.View())
	}
	h.Key("enter")
	if !ran {
		t.Fatal("action did not run")
	}
}

func TestVisualizerAndLyricsKeysWithPanelOpen(t *testing.T) {
	useFakeCava(t)
	useLyrics(t, syncedHandler)
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("v")
	if utils.GetConfig().Visualizer.Enabled || h.m.visualizer.On() {
		t.Fatal("v did nothing with the panel open")
	}
	h.Key("y")
	if utils.GetConfig().Lyrics.Enabled {
		t.Fatal("y did nothing with the panel open")
	}
	yml := readConfigYML(t)
	for _, want := range []string{"visualizer:\n  enabled: false", "lyrics:\n  enabled: false"} {
		if !strings.Contains(yml, want) {
			t.Fatalf("config.yml missing %q:\n%s", want, yml)
		}
	}
	h.Key("y")
	if !utils.GetConfig().Lyrics.Enabled {
		t.Fatal("second y did not turn lyrics back on")
	}
}

func TestSettingsMigrateLegacyOnStart(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LAZYSPOTIFY_STATE_DIR", filepath.Join(dir, "state", "lazyspotify"))
	off := false
	if err := state.Save("lyrics.json", struct {
		Off *bool `json:"off"`
	}{&off}); err != nil {
		t.Fatal(err)
	}
	newHarnessIn(t, dir, 120, 40)
	if !strings.Contains(readConfigYML(t), "lyrics:\n  enabled: true") {
		t.Fatalf("legacy lyrics choice not migrated:\n%s", readConfigYML(t))
	}
}

func TestSettingsLyricsNoteShown(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key(",")
	h.Key("down")
	if !strings.Contains(h.View(), "lrclib.net") {
		t.Fatalf("lyrics note missing:\n%s", h.View())
	}
}

func TestSettingsInFullHelp(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("?")
	if !strings.Contains(h.View(), ",      settings") {
		t.Fatalf("full help missing the settings key:\n%s", h.View())
	}
}
