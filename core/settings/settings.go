// Package settings is the list of options the in-app menu exposes, plus the
// write-back of changes to config.yml. Everything else in the config stays
// file-only.
package settings

import (
	"fmt"
	"slices"
	"sync"

	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

type Kind int

const (
	Bool Kind = iota
	Choice
	Int
)

// Setting is one menu row backed by a config key.
type Setting struct {
	Key     string // dotted config.yml path
	Label   string
	Note    string // shown under the menu while the row is selected
	Kind    Kind
	Choices []string // Choice
	Min     int      // Int
	Max     int
	Step    int
}

var all = []Setting{
	{Key: "theme.name", Label: "Theme", Kind: Choice, Choices: utils.ThemeNames()},
	{Key: "lyrics.enabled", Label: "Lyrics", Kind: Bool, Note: "Sends track, artist, album and duration to lrclib.net"},
	{Key: "visualizer.enabled", Label: "Visualizer", Kind: Bool, Note: "Needs cava on PATH"},
	{Key: "ui.cassette", Label: "Cassette style", Kind: Choice, Choices: utils.CassetteStyles},
	{Key: "ui.panel_width", Label: "Side panel width", Kind: Choice, Choices: utils.PanelWidths},
	{Key: "session.resume", Label: "Resume last session", Kind: Bool},
	{Key: "history.enabled", Label: "Listening history", Kind: Bool},
	{Key: "librespot.seek-step-ms", Label: "Seek step (ms)", Kind: Int, Min: 1000, Max: 30000, Step: 1000},
	{Key: "librespot.volume-step", Label: "Volume step", Kind: Int, Min: 5, Max: 50, Step: 5},
}

// All lists the exposed settings in menu order.
func All() []Setting { return slices.Clone(all) }

// Find returns the setting with this config key.
func Find(key string) (Setting, bool) {
	for _, s := range all {
		if s.Key == key {
			return s, true
		}
	}
	return Setting{}, false
}

// Get reads the setting's value from cfg: bool, string or int.
func (s Setting) Get(cfg utils.AppConfig) any {
	switch s.Key {
	case "theme.name":
		return cfg.Theme.Name
	case "lyrics.enabled":
		return cfg.Lyrics.Enabled
	case "visualizer.enabled":
		return cfg.Visualizer.Enabled
	case "ui.cassette":
		return cfg.UI.Cassette
	case "ui.panel_width":
		return cfg.UI.PanelWidth
	case "session.resume":
		return cfg.Session.Resume
	case "history.enabled":
		return cfg.History.Enabled
	case "librespot.seek-step-ms":
		return cfg.Librespot.SeekStepMs
	case "librespot.volume-step":
		return cfg.Librespot.VolumeStep
	}
	return nil
}

func (s Setting) put(cfg *utils.AppConfig, v any) {
	switch s.Key {
	case "theme.name":
		cfg.Theme.Name = v.(string)
	case "lyrics.enabled":
		cfg.Lyrics.Enabled = v.(bool)
	case "visualizer.enabled":
		cfg.Visualizer.Enabled = v.(bool)
	case "ui.cassette":
		cfg.UI.Cassette = v.(string)
	case "ui.panel_width":
		cfg.UI.PanelWidth = v.(string)
	case "session.resume":
		cfg.Session.Resume = v.(bool)
	case "history.enabled":
		cfg.History.Enabled = v.(bool)
	case "librespot.seek-step-ms":
		cfg.Librespot.SeekStepMs = v.(int)
	case "librespot.volume-step":
		cfg.Librespot.VolumeStep = v.(int)
	}
}

// Next is the value dir (+1 or -1) steps from cur: a bool flips, a choice
// cycles with wrap-around, a number steps and stops at its bounds.
func (s Setting) Next(cur any, dir int) any {
	switch s.Kind {
	case Bool:
		return !cur.(bool)
	case Choice:
		i := slices.Index(s.Choices, cur.(string))
		return s.Choices[((i+dir)%len(s.Choices)+len(s.Choices))%len(s.Choices)]
	}
	return min(max(cur.(int)+dir*s.Step, s.Min), s.Max)
}

// Format renders a value for the menu.
func (s Setting) Format(v any) string {
	if b, ok := v.(bool); ok {
		if b {
			return "on"
		}
		return "off"
	}
	return fmt.Sprint(v)
}

// Action is a menu row that does something instead of holding a value, e.g.
// "Clear cache". Run returns the notice to show.
type Action struct {
	ID    string
	Label string
	Run   func() string
}

var (
	actionsMu sync.Mutex
	actions   []Action
)

// RegisterAction adds a row to the menu, after the settings and before
// "Reset all". Call it from init or app start.
func RegisterAction(a Action) {
	actionsMu.Lock()
	defer actionsMu.Unlock()
	actions = append(actions, a)
}

// Actions lists the registered action rows.
func Actions() []Action {
	actionsMu.Lock()
	defer actionsMu.Unlock()
	return slices.Clone(actions)
}

// Set applies v to the in-memory config and writes it to config.yml. The
// in-memory change stands even when the write fails; the error says why the
// file was not updated.
func Set(key string, v any) error {
	s, ok := Find(key)
	if !ok {
		return fmt.Errorf("unknown setting %q", key)
	}
	cfg := utils.GetConfig()
	s.put(&cfg, v)
	utils.SetConfig(cfg)
	return editFile(utils.ConfigPath(), func(root *node) { root.set(key, v) })
}

// ResetAll restores every exposed setting to its default and removes the keys
// from config.yml, so later default changes still reach the user.
func ResetAll() error {
	cfg, def := utils.GetConfig(), utils.DefaultConfig()
	for _, s := range all {
		s.put(&cfg, s.Get(def))
	}
	utils.SetConfig(cfg)
	return editFile(utils.ConfigPath(), func(root *node) {
		for _, s := range all {
			root.remove(s.Key)
		}
	})
}

// ResetActions drops every registered action. Test seam.
func ResetActions() {
	actionsMu.Lock()
	defer actionsMu.Unlock()
	actions = nil
}
