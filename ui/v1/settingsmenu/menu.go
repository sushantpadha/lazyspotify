// Package settingsmenu builds the settings overlay (opened with ,) from the
// rows in core/settings.
package settingsmenu

import (
	"fmt"

	"github.com/dubeyKartikay/lazyspotify/core/settings"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/overlay"
)

const (
	ID           = "settings"
	ResetRowID   = "reset"
	ActionPrefix = "action:"
	labelWidth   = 22
)

// New opens the menu on the current config.
func New() *overlay.Model {
	return overlay.New(overlay.Config{
		ID:    ID,
		Title: "Settings",
		Hint:  "h/l change  enter toggle  esc close",
	}, Sections()...)
}

// Sections rebuilds the rows from the current config; hand them to SetSections after a change.
func Sections() []overlay.Section {
	cfg := utils.GetConfig()
	var rows []overlay.Row
	for _, s := range settings.All() {
		v := s.Get(cfg)
		val := s.Format(v)
		if s.Kind != settings.Bool {
			val = "‹ " + val + " ›"
		}
		rows = append(rows, overlay.Row{ID: s.Key, Label: fmt.Sprintf("%-*s %s", labelWidth, s.Label, val), Note: s.Note})
	}
	for _, a := range settings.Actions() {
		rows = append(rows, overlay.Row{ID: ActionPrefix + a.ID, Label: a.Label})
	}
	rows = append(rows, overlay.Row{ID: ResetRowID, Label: "Reset all to defaults"})
	return []overlay.Section{{Rows: rows}}
}
