package app

import (
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/core/settings"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/overlay"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/settingsmenu"
)

// F01 settings menu: , opens it, v and y flip their setting through the same
// setter. Every change is applied live and written to config.yml.

type settingsFeature struct{ noFeature }

// migrateSettings moves the legacy lyrics.json / visualizer.json choices into config.yml.
func migrateSettings() {
	if err := settings.MigrateLegacy(); err != nil {
		logger.Log.Warn().Err(err).Msg("migrating legacy lyrics/visualizer state failed")
	}
}

func (f *settingsFeature) key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	switch {
	case key.Matches(msg, m.keys.Settings):
		m.openOverlay(settingsmenu.New())
		return nil, true
	case key.Matches(msg, m.keys.Visualizer):
		return m.toggleSetting("visualizer.enabled"), true
	case key.Matches(msg, m.keys.Lyrics):
		return m.toggleSetting("lyrics.enabled"), true
	}
	return nil, false
}

func (f *settingsFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case overlay.SelectMsg:
		if msg.Overlay != settingsmenu.ID {
			return nil, false
		}
		return m.settingsSelect(msg.Row), true
	case overlay.ConfirmMsg:
		if msg.Overlay != settingsmenu.ID {
			return nil, false
		}
		if !msg.Yes {
			return nil, true
		}
		return m.resetSettings(), true
	}
	return nil, false
}

// settingsOverlayKey handles the keys the shared overlay doesn't: h/l and the
// arrows change a row, space toggles it.
func (m *Model) settingsOverlayKey(k tea.KeyPressMsg) (tea.Cmd, bool) {
	if !m.overlayOpen(settingsmenu.ID) || m.overlay.Asking() {
		return nil, false
	}
	dir := 0
	switch k.String() {
	case "h", "left":
		dir = -1
	case "l", "right", "space", " ":
		dir = 1
	default:
		return nil, false
	}
	row, ok := m.overlay.Selected()
	if !ok {
		return nil, true
	}
	return m.stepSetting(row.ID, dir), true
}

func (m *Model) settingsSelect(row overlay.Row) tea.Cmd {
	switch {
	case row.ID == settingsmenu.ResetRowID:
		m.overlay.Ask("Reset all settings to defaults?", row)
		return nil
	case strings.HasPrefix(row.ID, settingsmenu.ActionPrefix):
		for _, a := range settings.Actions() {
			if settingsmenu.ActionPrefix+a.ID == row.ID {
				m.showNotice(a.Run())
			}
		}
		return nil
	}
	return m.stepSetting(row.ID, 1)
}

func (m *Model) stepSetting(key string, dir int) tea.Cmd {
	s, ok := settings.Find(key)
	if !ok {
		return nil
	}
	return m.changeSetting(s, s.Next(s.Get(utils.GetConfig()), dir))
}

// toggleSetting is the v / y path: the same setter the menu uses.
func (m *Model) toggleSetting(key string) tea.Cmd {
	s, _ := settings.Find(key)
	return m.changeSetting(s, s.Next(s.Get(utils.GetConfig()), 1))
}

// changeSetting saves v, applies it live and refreshes the menu if it is open.
// A failed write shows a notice; the change still holds until the app exits.
func (m *Model) changeSetting(s settings.Setting, v any) tea.Cmd {
	if err := settings.Set(s.Key, v); err != nil {
		logger.Log.Warn().Err(err).Str("key", s.Key).Msg("saving setting failed")
		m.showNotice("Couldn't save settings")
	}
	return m.settingsApplied()
}

func (m *Model) resetSettings() tea.Cmd {
	if err := settings.ResetAll(); err != nil {
		logger.Log.Warn().Err(err).Msg("resetting settings failed")
		m.showNotice("Couldn't save settings")
	}
	return m.settingsApplied()
}

// settingsApplied makes the whole app follow the current config. Cheap, so
// every change re-applies everything instead of switching on the key.
func (m *Model) settingsApplied() tea.Cmd {
	cfg := utils.GetConfig()
	m.history.SetEnabled(cfg.History.Enabled)
	m.help = restyledHelp(m.help, m.width)
	m.mediaCenter.Restyle()
	m.visualizer.Refresh()
	if m.overlayOpen(settingsmenu.ID) {
		m.overlay.SetSections(settingsmenu.Sections()...)
	}
	return m.lyrics.Refresh()
}

func restyledHelp(old help.Model, width int) help.Model {
	h := newHelpModel()
	h.ShowAll = old.ShowAll
	h.SetWidth(width)
	return h
}
