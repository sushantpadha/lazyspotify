package utils

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/spf13/viper"
)

// Built-in theme names accepted by theme.name. ui/v1/theme defines their colours.
const (
	ThemeDefault = "default"
	ThemeGruvbox = "gruvbox"
	ThemeMono    = "mono"
)

// ThemeColorKeys lists the keys accepted under theme.colors. ui/v1/theme maps
// each to a colour slot.
var ThemeColorKeys = []string{
	"muted", "text", "bright", "accent", "accent_dim", "title", "tape",
	"ok", "error", "link", "reel", "label_bg", "visualizer",
}

var themeNames = []string{ThemeDefault, ThemeGruvbox, ThemeMono}

// ThemeNames lists the built-in theme names. The copy keeps callers from
// changing validation.
func ThemeNames() []string { return slices.Clone(themeNames) }

// ThemeConfig is the theme section: a built-in name plus per-key colour
// overrides (theme.colors.<key>: "#rrggbb"). After LoadConfig the name is a
// known theme and every override is a lowercase #rrggbb.
type ThemeConfig struct {
	Name   string            `mapstructure:"name"`
	Colors map[string]string `mapstructure:"colors"`
}

// keepNullThemeColors puts back theme.colors keys whose YAML value was null as
// "", so normalizeThemeConfig can warn. An unquoted `accent: #8ec07c` is a YAML
// comment: the key arrives null and Unmarshal drops it without a trace.
func keepNullThemeColors(v *viper.Viper, tc *ThemeConfig) {
	raw, _ := v.Get("theme.colors").(map[string]any)
	for key, val := range raw {
		if val != nil {
			continue
		}
		if tc.Colors == nil {
			tc.Colors = map[string]string{}
		}
		tc.Colors[key] = ""
	}
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// normalizeThemeConfig falls back to the default theme for an unknown name and
// drops overrides that are not #rrggbb, recording a warning for each.
func normalizeThemeConfig(tc ThemeConfig) ThemeConfig {
	out := ThemeConfig{Name: strings.ToLower(strings.TrimSpace(tc.Name))}
	if out.Name == "" {
		out.Name = ThemeDefault
	}
	if !slices.Contains(themeNames, out.Name) {
		warnConfig(fmt.Sprintf("unknown theme.name %q; using %q (known: %s)", tc.Name, ThemeDefault, strings.Join(themeNames, ", ")))
		out.Name = ThemeDefault
	}
	for key, val := range tc.Colors {
		val = strings.TrimSpace(val)
		key = strings.ToLower(key)
		if !slices.Contains(ThemeColorKeys, key) {
			warnConfig(fmt.Sprintf("ignoring unknown theme.colors.%s (known: %s)", key, strings.Join(ThemeColorKeys, ", ")))
			continue
		}
		if val == "" {
			warnConfig(fmt.Sprintf("theme.colors.%s: quote hex colours, e.g. \"#8ec07c\" (an unquoted # starts a YAML comment)", key))
			continue
		}
		if !hexColor.MatchString(val) {
			warnConfig(fmt.Sprintf("ignoring theme.colors.%s %q: want \"#rrggbb\"", key, val))
			continue
		}
		if out.Colors == nil {
			out.Colors = map[string]string{}
		}
		out.Colors[key] = strings.ToLower(val)
	}
	return out
}

var (
	configWarningsMu sync.Mutex
	configWarnings   []string
)

// warnConfig records a config problem that did not stop loading. utils loads
// before the logger exists, so the logger drains these at its init.
func warnConfig(msg string) {
	configWarningsMu.Lock()
	defer configWarningsMu.Unlock()
	configWarnings = append(configWarnings, msg)
}

// ConfigWarnings returns and clears the warnings recorded while loading config.
func ConfigWarnings() []string {
	configWarningsMu.Lock()
	defer configWarningsMu.Unlock()
	w := configWarnings
	configWarnings = nil
	return w
}
