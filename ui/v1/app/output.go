package app

import (
	"context"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/core/output"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"github.com/dubeyKartikay/lazyspotify/librespot"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/overlay"
)

// C5 output device (ticket 06): o opens the output picker, saved device re-applied on ready.

const (
	outputOverlayID = "output"
	outputTimeout   = 5 * time.Second
)

type outputFeature struct {
	noFeature
	// list returns the device names; tests replace it (PATH is empty there).
	list    func() ([]string, error)
	current string // "" = system default
	loaded  bool
}

type outputListedMsg struct {
	devices []string
	err     error
}

type outputSetMsg struct {
	device string
	err    error
}

func defaultOutputList() ([]string, error) {
	return output.List(output.Exec, librespot.ResolveAudioBackend(utils.GetConfig()))
}

func (f *outputFeature) load() {
	if f.loaded {
		return
	}
	f.loaded = true
	dev, err := output.Load()
	if err != nil {
		logger.Log.Warn().Err(err).Msg("loading saved output failed; using the default")
	}
	f.current = dev
}

func (f *outputFeature) key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if m.mediaCenter.IsOpen() || !key.Matches(msg, m.keys.Output) {
		return nil, false
	}
	list := f.list
	if list == nil {
		list = defaultOutputList
	}
	return func() tea.Msg {
		d, err := list()
		return outputListedMsg{devices: d, err: err}
	}, true
}

func (f *outputFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case outputListedMsg:
		if msg.err != nil {
			logger.Log.Warn().Err(msg.err).Msg("listing outputs failed")
			m.showNotice("Can't list outputs")
			return nil, true
		}
		f.load()
		rows := []overlay.Row{f.row("")}
		for _, d := range msg.devices {
			rows = append(rows, f.row(d))
		}
		m.openOverlay(overlay.New(overlay.Config{
			ID: outputOverlayID, Title: "Output", Hint: "enter select  esc close",
		}, overlay.Section{Rows: rows}))
		return nil, true
	case overlay.SelectMsg:
		if msg.Overlay != outputOverlayID {
			return nil, false
		}
		dev := msg.Row.ID
		m.closeOverlay()
		return func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), outputTimeout)
			defer cancel()
			return outputSetMsg{device: dev, err: m.player.SetOutput(ctx, dev)}
		}, true
	case outputSetMsg:
		if msg.err != nil {
			m.showNotice("Failed to set output: " + msg.err.Error())
			return nil, true
		}
		f.current, f.loaded = msg.device, true
		if err := output.Save(msg.device); err != nil {
			logger.Log.Warn().Err(err).Msg("saving output failed")
		}
		m.showNotice("Output: " + outputLabel(msg.device))
		return nil, true
	}
	return nil, false
}

// ready re-applies a saved non-default device; errors are only logged.
func (f *outputFeature) ready(m *Model) tea.Cmd {
	f.load()
	dev := f.current
	if dev == "" {
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), outputTimeout)
		defer cancel()
		if err := m.player.SetOutput(ctx, dev); err != nil {
			logger.Log.Warn().Err(err).Str("device", dev).Msg("re-applying saved output failed")
		}
		return nil
	}
}

func (f *outputFeature) row(device string) overlay.Row {
	r := overlay.Row{ID: device, Label: outputLabel(device)}
	if device == f.current {
		r.Mark = overlay.MarkCurrent
	}
	return r
}

func outputLabel(device string) string {
	if device == "" {
		return "System default"
	}
	return device
}
