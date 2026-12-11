package utils

import (
	"fmt"
	"slices"
	"strings"
)

// Values accepted by ui.cassette and ui.panel_width.
const (
	CassetteClassic = "classic"
	CassetteMinimal = "minimal"
	PanelNarrow     = "narrow"
	PanelMedium     = "medium"
	PanelWide       = "wide"
)

// CassetteStyles and PanelWidths list the accepted values.
var (
	CassetteStyles = []string{CassetteClassic, CassetteMinimal}
	PanelWidths    = []string{PanelNarrow, PanelMedium, PanelWide}
)

// UIConfig is the ui section.
type UIConfig struct {
	Cassette   string `mapstructure:"cassette"`
	PanelWidth string `mapstructure:"panel_width"`
}

// normalizeUIConfig lowercases both values and falls back to the default,
// with a warning, for an unknown one.
func normalizeUIConfig(c UIConfig) UIConfig {
	pick := func(key, val string, known []string, def string) string {
		v := strings.ToLower(strings.TrimSpace(val))
		if slices.Contains(known, v) {
			return v
		}
		warnConfig(fmt.Sprintf("unknown %s %q; using %q (known: %s)", key, val, def, strings.Join(known, ", ")))
		return def
	}
	return UIConfig{
		Cassette:   pick("ui.cassette", c.Cassette, CassetteStyles, CassetteClassic),
		PanelWidth: pick("ui.panel_width", c.PanelWidth, PanelWidths, PanelMedium),
	}
}
