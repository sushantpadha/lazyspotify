package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/core/state"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

// setup points the config and state dirs at temp dirs and returns config.yml's path.
func setup(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	t.Setenv("LAZYSPOTIFY_STATE_DIR", filepath.Join(dir, "state"))
	t.Cleanup(utils.SetConfig(utils.DefaultConfig()))
	path := utils.ConfigPath()
	if content != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSetKeepsCommentsAndOrder(t *testing.T) {
	path := setup(t, "# my config\nauth:\n  client_id: abc # keep me\ntheme:\n  name: default # pick one\n  colors:\n    accent: \"#112233\"\nlibrespot:\n  port: 4040\n")
	if err := Set("theme.name", "gruvbox"); err != nil {
		t.Fatal(err)
	}
	if err := Set("lyrics.enabled", true); err != nil { // parent map missing
		t.Fatal(err)
	}
	if err := Set("librespot.volume-step", 10); err != nil {
		t.Fatal(err)
	}
	want := "# my config\nauth:\n  client_id: abc # keep me\ntheme:\n  name: gruvbox # pick one\n  colors:\n    accent: \"#112233\"\nlibrespot:\n  port: 4040\n  volume-step: 10\nlyrics:\n  enabled: true\n"
	if got := read(t, path); got != want {
		t.Fatalf("config.yml:\n%s\nwant:\n%s", got, want)
	}
	if got := utils.GetConfig(); got.Theme.Name != "gruvbox" || !got.Lyrics.Enabled || got.Librespot.VolumeStep != 10 {
		t.Fatalf("in-memory config not updated: %+v", got)
	}
	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 1 {
		t.Fatalf("temp files left behind: %v", entries)
	}
}

func TestSetCreatesMissingFile(t *testing.T) {
	path := setup(t, "")
	if err := Set("history.enabled", false); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "history:\n  enabled: false\n" {
		t.Fatalf("got %q", got)
	}
}

func TestSetWriteFailureKeepsMemory(t *testing.T) {
	path := setup(t, "")
	if err := os.MkdirAll(path, 0o755); err != nil { // config.yml is a directory
		t.Fatal(err)
	}
	if err := Set("session.resume", false); err == nil {
		t.Fatal("want a write error")
	}
	if utils.GetConfig().Session.Resume {
		t.Fatal("in-memory change lost")
	}
}

func TestResetAllRemovesKeys(t *testing.T) {
	path := setup(t, "# c\nauth:\n  client_id: abc\ntheme:\n  name: mono\n  colors:\n    accent: \"#112233\"\nlyrics:\n  enabled: true\n  provider: lrclib\nsession:\n  resume: false\n")
	cfg := utils.GetConfig()
	cfg.Theme.Name, cfg.Lyrics.Enabled, cfg.Session.Resume = "mono", true, false
	utils.SetConfig(cfg)
	if err := ResetAll(); err != nil {
		t.Fatal(err)
	}
	want := "# c\nauth:\n  client_id: abc\ntheme:\n  colors:\n    accent: \"#112233\"\nlyrics:\n  provider: lrclib\n"
	if got := read(t, path); got != want {
		t.Fatalf("config.yml:\n%s\nwant:\n%s", got, want)
	}
	if got := utils.GetConfig(); got.Theme.Name != "default" || got.Lyrics.Enabled || !got.Session.Resume {
		t.Fatalf("not reset in memory: %+v", got)
	}
}

func TestNext(t *testing.T) {
	theme, _ := Find("theme.name")
	if got := theme.Next("mono", 1); got != "default" {
		t.Fatalf("wrap: %v", got)
	}
	if got := theme.Next("default", -1); got != "mono" {
		t.Fatalf("wrap back: %v", got)
	}
	seek, _ := Find("librespot.seek-step-ms")
	if got := seek.Next(30000, 1); got != 30000 {
		t.Fatalf("max: %v", got)
	}
	if got := seek.Next(5000, -1); got != 4000 {
		t.Fatalf("step: %v", got)
	}
}

func saveLegacy(t *testing.T, file string, off bool) {
	t.Helper()
	if err := state.Save(file, legacyState{Off: &off}); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateLegacy(t *testing.T) {
	t.Run("on with no config key", func(t *testing.T) {
		path := setup(t, "")
		saveLegacy(t, "lyrics.json", false)
		if err := MigrateLegacy(); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(read(t, path), "lyrics:\n  enabled: true") || !utils.GetConfig().Lyrics.Enabled {
			t.Fatalf("lyrics not carried over:\n%s", read(t, path))
		}
		dir, _ := state.Dir()
		if _, err := os.Stat(filepath.Join(dir, "lyrics.json")); err == nil {
			t.Fatal("legacy file left behind")
		}
	})
	t.Run("off beats an explicit on", func(t *testing.T) {
		path := setup(t, "visualizer:\n  enabled: true # hi\n")
		cfg := utils.GetConfig()
		cfg.Visualizer.Enabled = true
		utils.SetConfig(cfg)
		saveLegacy(t, "visualizer.json", true)
		if err := MigrateLegacy(); err != nil {
			t.Fatal(err)
		}
		if got := read(t, path); got != "visualizer:\n  enabled: false # hi\n" {
			t.Fatalf("got %q", got)
		}
	})
	t.Run("no legacy file", func(t *testing.T) {
		path := setup(t, "")
		if err := MigrateLegacy(); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); err == nil || utils.GetConfig().Lyrics.Enabled {
			t.Fatal("nothing should change")
		}
	})
	t.Run("config key wins over saved on", func(t *testing.T) {
		path := setup(t, "lyrics:\n  enabled: false\n")
		saveLegacy(t, "lyrics.json", false)
		if err := MigrateLegacy(); err != nil {
			t.Fatal(err)
		}
		if got := read(t, path); got != "lyrics:\n  enabled: false\n" {
			t.Fatalf("got %q", got)
		}
	})
}
