package app

import (
	"context"
	"slices"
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

// outputGoneMsg says the saved device is no longer listed.
type outputGoneMsg struct{ device string }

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

func (f *outputFeature) lister() func() ([]string, error) {
	if f.list == nil {
		return defaultOutputList
	}
	return f.list
}

func (f *outputFeature) key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if m.mediaCenter.IsOpen() || !key.Matches(msg, m.keys.Output) {
		return nil, false
	}
	list := f.lister()
	return func() tea.Msg {
		d, err := list()
		return outputListedMsg{devices: d, err: err}
	}, true
}

func (f *outputFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case outputListedMsg:
		if m.overlay != nil { // the list took a moment; don't cover another overlay
			return nil, true
		}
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
		dev, prev := msg.Row.ID, f.current
		m.closeOverlay()
		return func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), outputTimeout)
			defer cancel()
			err := m.player.SetOutput(ctx, dev)
			if err != nil {
				// The daemon may have closed the old device before failing to
				// open the new one; put it back, best effort.
				rctx, rcancel := context.WithTimeout(context.Background(), outputTimeout)
				defer rcancel()
				if rerr := m.player.SetOutput(rctx, prev); rerr != nil {
					logger.Log.Warn().Err(rerr).Str("device", prev).Msg("restoring previous output failed")
				}
			}
			return outputSetMsg{device: dev, err: err}
		}, true
	case outputGoneMsg:
		if f.current == msg.device {
			f.current = ""
			if err := output.Save(""); err != nil {
				logger.Log.Warn().Err(err).Msg("clearing saved output failed")
			}
		}
		return nil, true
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

// ready re-applies a saved non-default device if it is still listed, else
// forgets it. Errors are only logged.
func (f *outputFeature) ready(m *Model) tea.Cmd {
	f.load()
	dev, list := f.current, f.lister()
	if dev == "" {
		return nil
	}
	return func() tea.Msg {
		devices, err := list()
		if err != nil {
			logger.Log.Warn().Err(err).Str("device", dev).Msg("listing outputs failed; not re-applying the saved output")
			return nil
		}
		if !slices.Contains(devices, dev) {
			logger.Log.Warn().Str("device", dev).Msg("saved output is no longer listed; using the default")
			return outputGoneMsg{device: dev}
		}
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
