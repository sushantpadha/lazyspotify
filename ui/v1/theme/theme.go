// Package theme holds the UI's named colours. Components look colours up with
// Current() instead of hardcoding them, so theme.name and theme.colors in the
// config restyle the whole UI.
package theme

import (
	"image/color"
	"sync"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

// Theme is a set of named colours. Each field's config key is given beside it.
type Theme struct {
	Name      string
	Themed    bool        // false for the untouched default: bubbles keep their own styles
	Muted     color.Color // muted: hints, descriptions, pager, panel borders
	Text      color.Color // text: normal text
	Bright    color.Color // bright: emphasised text (pressed button icon, screws)
	Accent    color.Color // accent: selection, headers, cassette shell, buttons
	AccentDim color.Color // accent_dim: frame borders, selected description
	Title     color.Color // title: titles, status badges, shuffle/repeat marks
	Tape      color.Color // tape: cassette tape window
	OK        color.Color // ok: ready status, time, pressed button, success hints
	Error     color.Color // error: errors
	Link      color.Color // link: URLs
	Reel      color.Color // reel: cassette reels and label text
	LabelBg   color.Color // label_bg: cassette label background
	Viz       color.Color // visualizer: visualizer bars
}

// Keys lists the config keys accepted under theme.colors, in field order.
var Keys = utils.ThemeColorKeys

func (t *Theme) slot(key string) *color.Color {
	switch key {
	case "muted":
		return &t.Muted
	case "text":
		return &t.Text
	case "bright":
		return &t.Bright
	case "accent":
		return &t.Accent
	case "accent_dim":
		return &t.AccentDim
	case "title":
		return &t.Title
	case "tape":
		return &t.Tape
	case "ok":
		return &t.OK
	case "error":
		return &t.Error
	case "link":
		return &t.Link
	case "reel":
		return &t.Reel
	case "label_bg":
		return &t.LabelBg
	case "visualizer":
		return &t.Viz
	}
	return nil
}

// Default is the original palette: the 16 ANSI colours the UI always used.
func Default() Theme {
	return Theme{
		Name:      utils.ThemeDefault,
		Muted:     lipgloss.BrightBlack,
		Text:      lipgloss.White,
		Bright:    lipgloss.BrightWhite,
		Accent:    lipgloss.BrightCyan,
		AccentDim: lipgloss.Cyan,
		Title:     lipgloss.BrightYellow,
		Tape:      lipgloss.Yellow,
		OK:        lipgloss.BrightGreen,
		Error:     lipgloss.BrightRed,
		Link:      lipgloss.BrightBlue,
		Reel:      lipgloss.BrightMagenta,
		LabelBg:   lipgloss.Black,
		Viz:       lipgloss.Green,
	}
}

// Gruvbox is the gruvbox dark palette.
func Gruvbox() Theme {
	c := lipgloss.Color
	return Theme{
		Name:      utils.ThemeGruvbox,
		Muted:     c("#928374"),
		Text:      c("#ebdbb2"),
		Bright:    c("#fbf1c7"),
		Accent:    c("#8ec07c"),
		AccentDim: c("#689d6a"),
		Title:     c("#fabd2f"),
		Tape:      c("#d79921"),
		OK:        c("#b8bb26"),
		Error:     c("#fb4934"),
		Link:      c("#83a598"),
		Reel:      c("#d3869b"),
		LabelBg:   c("#282828"),
		Viz:       c("#98971a"),
	}
}

// Mono is greyscale: structure comes from brightness and bold alone.
func Mono() Theme {
	c := lipgloss.Color
	return Theme{
		Name:      utils.ThemeMono,
		Muted:     c("#808080"),
		Text:      c("#c0c0c0"),
		Bright:    c("#ffffff"),
		Accent:    c("#ffffff"),
		AccentDim: c("#a0a0a0"),
		Title:     c("#ffffff"),
		Tape:      c("#a0a0a0"),
		OK:        c("#e0e0e0"),
		Error:     c("#ffffff"),
		Link:      c("#e0e0e0"),
		Reel:      c("#c0c0c0"),
		LabelBg:   c("#000000"),
		Viz:       c("#c0c0c0"),
	}
}

// Builtin returns the built-in theme called name, or Default when there is none.
func Builtin(name string) Theme {
	switch name {
	case utils.ThemeGruvbox:
		return Gruvbox()
	case utils.ThemeMono:
		return Mono()
	}
	return Default()
}

// FromConfig builds a theme from the config section: the named built-in with
// each known colours.<key> override applied. utils validates names and hex
// values while loading; unknown keys are skipped here.
func FromConfig(tc utils.ThemeConfig) Theme {
	t := Builtin(tc.Name)
	t.Themed = t.Name != utils.ThemeDefault
	for key, hex := range tc.Colors {
		if slot := t.slot(key); slot != nil {
			*slot = lipgloss.Color(hex)
			t.Themed = true
		}
	}
	return t
}

var (
	cacheMu  sync.Mutex
	cacheGen uint64
	cached   *Theme
)

// Current is the theme of the loaded config. It is cached and rebuilt only
// when utils.SetConfig swaps the config (the test seam).
func Current() Theme {
	gen := utils.ConfigGeneration()
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if cached == nil || cacheGen != gen {
		t := FromConfig(utils.GetConfig().Theme)
		cached, cacheGen = &t, gen
	}
	return *cached
}

// StyleInput themes a text input's prompt, text, placeholder and cursor.
// It does nothing for the untouched default theme.
func (t Theme) StyleInput(in *textinput.Model) {
	if !t.Themed {
		return
	}
	s := in.Styles()
	for _, st := range []*textinput.StyleState{&s.Focused, &s.Blurred} {
		st.Prompt = st.Prompt.Foreground(t.Muted)
		st.Text = st.Text.Foreground(t.Text)
		st.Placeholder = st.Placeholder.Foreground(t.Muted)
		st.Suggestion = st.Suggestion.Foreground(t.Muted)
	}
	s.Cursor.Color = t.Accent
	in.SetStyles(s)
}

// StyleHelp themes the help bar: keys in muted, descriptions in text.
// It does nothing for the untouched default theme.
func (t Theme) StyleHelp(h *help.Model) {
	if !t.Themed {
		return
	}
	s := h.Styles
	s.ShortKey = s.ShortKey.Foreground(t.Muted)
	s.ShortDesc = s.ShortDesc.Foreground(t.Text)
	s.ShortSeparator = s.ShortSeparator.Foreground(t.Muted)
	s.FullKey = s.FullKey.Foreground(t.Muted)
	s.FullDesc = s.FullDesc.Foreground(t.Text)
	s.FullSeparator = s.FullSeparator.Foreground(t.Muted)
	s.Ellipsis = s.Ellipsis.Foreground(t.Muted)
	h.Styles = s
}

// StyleList themes a list's chrome: title bar, status line, pagination and
// its help line. It does nothing for the untouched default theme.
func (t Theme) StyleList(s *list.Styles) {
	if !t.Themed {
		return
	}
	s.Title = s.Title.Background(t.AccentDim).Foreground(t.LabelBg)
	s.Spinner = s.Spinner.Foreground(t.Accent)
	s.StatusBar = s.StatusBar.Foreground(t.Muted)
	s.StatusEmpty = s.StatusEmpty.Foreground(t.Muted)
	s.StatusBarActiveFilter = s.StatusBarActiveFilter.Foreground(t.Accent)
	s.StatusBarFilterCount = s.StatusBarFilterCount.Foreground(t.Muted)
	s.PaginationStyle = s.PaginationStyle.Foreground(t.Muted)
	s.HelpStyle = s.HelpStyle.Foreground(t.Muted)
	s.ActivePaginationDot = s.ActivePaginationDot.Foreground(t.Accent)
	s.InactivePaginationDot = s.InactivePaginationDot.Foreground(t.Muted)
	s.ArabicPagination = s.ArabicPagination.Foreground(t.Muted)
	s.DividerDot = s.DividerDot.Foreground(t.Muted)
}
