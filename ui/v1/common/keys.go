package common

import (
	"charm.land/bubbles/v2/key"
)

type AppKeyMap struct {
	ToggleHelp     key.Binding
	Quit           key.Binding
	CycleLibrary   key.Binding
	Search         key.Binding
	Cancel         key.Binding
	MoreInfo       key.Binding
	InfoScrollUp   key.Binding
	InfoScrollDown key.Binding
	Select         key.Binding
	Back           key.Binding
	NextPage       key.Binding
	PrevPage       key.Binding
	TogglePanel    key.Binding
	PlayPause      key.Binding
	SeekForward    key.Binding
	SeekBackward   key.Binding
	NextTrack      key.Binding
	PrevTrack      key.Binding
	VolumeDown     key.Binding
	VolumeUp       key.Binding
	Shuffle        key.Binding
	ZenMode        key.Binding
	Recent         key.Binding
	Visualizer     key.Binding
	Redraw         key.Binding
	Filter         key.Binding
	Lyrics         key.Binding
	AddToQueue     key.Binding
	OpenQueue      key.Binding
	Repeat         key.Binding
	Like           key.Binding
	AddToPlaylist  key.Binding
	Output         key.Binding
	Settings       key.Binding
	Pin            key.Binding
	MediaPanelOpen bool
	InfoOpen       bool
}

func NewAppKeyMap() AppKeyMap {
	return AppKeyMap{
		ToggleHelp: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "toggle help"),
		),
		Quit: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "quit"),
		),
		CycleLibrary: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "next tab/column"),
		),
		Search: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "search"),
		),
		Cancel: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "cancel"),
		),
		MoreInfo: key.NewBinding(
			key.WithKeys("i"),
			key.WithHelp("i", "more info"),
		),
		InfoScrollUp: key.NewBinding(
			key.WithKeys("ctrl+u"),
			key.WithHelp("ctrl+u", "scroll info up"),
		),
		InfoScrollDown: key.NewBinding(
			key.WithKeys("ctrl+d"),
			key.WithHelp("ctrl+d", "scroll info down"),
		),
		Select: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "select item"),
		),
		Back: key.NewBinding(
			key.WithKeys("backspace", "delete"),
			key.WithHelp("del", "back"),
		),
		NextPage: key.NewBinding(
			key.WithKeys("right", "l", "]"),
			key.WithHelp("right/l/]", "next page"),
		),
		PrevPage: key.NewBinding(
			key.WithKeys("left", "h", "["),
			key.WithHelp("left/h/[", "prev page"),
		),
		TogglePanel: key.NewBinding(
			key.WithKeys("P"),
			key.WithHelp("P", "cycle panel"),
		),
		PlayPause: key.NewBinding(
			key.WithKeys(" ", "space", "p"),
			key.WithHelp("space/p", "play pause"),
		),
		SeekForward: key.NewBinding(
			key.WithKeys("right", "l", "ctrl+f", "]"),
			key.WithHelp("right/l/]", "seek +"),
		),
		SeekBackward: key.NewBinding(
			key.WithKeys("left", "h", "ctrl+b", "["),
			key.WithHelp("left/h/[", "seek -"),
		),
		NextTrack: key.NewBinding(
			key.WithKeys("n", "ctrl+s"),
			key.WithHelp("n", "next"),
		),
		PrevTrack: key.NewBinding(
			key.WithKeys("N", "ctrl+r"),
			key.WithHelp("N", "previous"),
		),
		VolumeDown: key.NewBinding(
			key.WithKeys("j", "ctrl+p"),
			key.WithHelp("j", "volume -"),
		),
		VolumeUp: key.NewBinding(
			key.WithKeys("k", "ctrl+n"),
			key.WithHelp("k", "volume +"),
		),
		Shuffle: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "shuffle"),
		),
		ZenMode: key.NewBinding(
			key.WithKeys("z"),
			key.WithHelp("z", "zen mode"),
		),
		Recent: key.NewBinding(
			key.WithKeys("R"),
			key.WithHelp("R", "recent: tracks/contexts"),
		),
		Visualizer: key.NewBinding(
			key.WithKeys("v"),
			key.WithHelp("v", "visualizer"),
		),
		Redraw: key.NewBinding(
			key.WithKeys("ctrl+l"),
			key.WithHelp("ctrl+l", "redraw"),
		),
		Filter: key.NewBinding(
			key.WithKeys("f"),
			key.WithHelp("f", "filter list"),
		),
		Lyrics: key.NewBinding(
			key.WithKeys("y"),
			key.WithHelp("y", "lyrics"),
		),
		AddToQueue: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "add to queue"),
		),
		OpenQueue: key.NewBinding(
			key.WithKeys("Q"),
			key.WithHelp("Q", "queue"),
		),
		Repeat: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "repeat"),
		),
		Like: key.NewBinding(
			key.WithKeys("L"),
			key.WithHelp("L", "like"),
		),
		AddToPlaylist: key.NewBinding(
			key.WithKeys("+"),
			key.WithHelp("+", "add to playlist"),
		),
		Output: key.NewBinding(
			key.WithKeys("o"),
			key.WithHelp("o", "output device"),
		),
		Settings: key.NewBinding(
			key.WithKeys(","),
			key.WithHelp(",", "settings"),
		),
		Pin: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "pin playlist"),
		),
	}
}

func (k AppKeyMap) ShortHelp() []key.Binding {
	bindings := []key.Binding{k.ToggleHelp, k.Quit, k.TogglePanel}
	return bindings
}

func (k AppKeyMap) FullHelp() [][]key.Binding {
	help := [][]key.Binding{
		{k.ToggleHelp, k.Quit, k.TogglePanel, k.Redraw, k.Settings},
	}
	if k.MediaPanelOpen {
		if k.InfoOpen {
			closeInfo := key.NewBinding(
				key.WithKeys("i", "esc", "backspace", "delete"),
				key.WithHelp("i/esc/del", "close info"),
			)
			scrollInfo := key.NewBinding(
				key.WithKeys("ctrl+u", "ctrl+d"),
				key.WithHelp("ctrl+u/d", "scroll info"),
			)
			return append(help,
				[]key.Binding{k.CycleLibrary, k.Search, k.Select, closeInfo},
				[]key.Binding{k.NextPage, k.PrevPage, scrollInfo},
			)
		}
		return append(help,
			[]key.Binding{k.CycleLibrary, k.Search, k.MoreInfo, k.Select, k.Back, k.NextPage, k.PrevPage},
			[]key.Binding{k.AddToQueue, k.Like, k.AddToPlaylist, k.Pin, k.OpenQueue, k.Visualizer, k.Lyrics},
		)
	}
	return append(help,
		[]key.Binding{k.PlayPause, k.SeekForward, k.SeekBackward},
		[]key.Binding{k.VolumeDown, k.VolumeUp, k.NextTrack, k.PrevTrack, k.Shuffle, k.Visualizer, k.Lyrics},
		[]key.Binding{k.Repeat, k.Like, k.AddToPlaylist, k.Output, k.OpenQueue},
	)
}

func (k AppKeyMap) WithMediaPanelOpen(open bool) AppKeyMap {
	k.MediaPanelOpen = open
	return k
}

func (k AppKeyMap) WithInfoOpen(open bool) AppKeyMap {
	k.InfoOpen = open
	return k
}
