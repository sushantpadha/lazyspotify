// Package lyrics is the lyrics pane: it fetches lyrics for the current track
// in the background and renders them around the playback position.
package lyrics

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/theme"

	"github.com/dubeyKartikay/lazyspotify/core/logger"
	core "github.com/dubeyKartikay/lazyspotify/core/lyrics"
	"github.com/dubeyKartikay/lazyspotify/core/textutil"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

const (
	fetchTimeout = 10 * time.Second
	minRows      = 3 // below this the pane is hidden
)

type status int

const (
	idle    status = iota // no track yet
	loading               // request in flight
	ready                 // result in hand (may be "no lyrics")
	failed                // network error; retried on the next metadata event
)

// LoadedMsg carries a fetch result back to Update.
type LoadedMsg struct {
	uri string
	res core.Result
	err error
}

type Model struct {
	provider core.Provider
	q        core.Query // current track
	state    status
	res      core.Result
	scroll   int // first plain line shown
	rows     int // body rows of the last View, the scroll step
}

// New builds the pane; lyrics.enabled in the config switches it on and off live.
// p is the lyrics source.
func New(p core.Provider) *Model { return &Model{provider: p} }

// On reports whether lyrics.enabled is set.
func (m *Model) On() bool { return utils.GetConfig().Lyrics.Enabled }

// Refresh fetches for the current track after lyrics.enabled changed.
func (m *Model) Refresh() tea.Cmd { return m.fetch() }

// OnMetadata records the current track and fetches its lyrics when the pane is on.
func (m *Model) OnMetadata(q core.Query) tea.Cmd {
	if q.URI != m.q.URI {
		m.q, m.state, m.res, m.scroll = q, idle, core.Result{}, 0
	}
	return m.fetch()
}

func (m *Model) fetch() tea.Cmd {
	if !m.On() || m.q.URI == "" || (m.state != idle && m.state != failed) {
		return nil
	}
	m.state = loading
	q, p := m.q, m.provider
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
		defer cancel()
		res, err := core.Lookup(ctx, p, q)
		return LoadedMsg{uri: q.URI, res: res, err: err}
	}
}

// Update consumes LoadedMsg. Results for a track that is no longer current are dropped.
func (m *Model) Update(msg tea.Msg) bool {
	lm, ok := msg.(LoadedMsg)
	if !ok {
		return false
	}
	if lm.uri != m.q.URI || m.state != loading {
		return true
	}
	if lm.err != nil {
		logger.Log.Warn().Err(lm.err).Msg("lyrics fetch failed")
		m.state = failed
		return true
	}
	m.load(m.q, lm.res)
	return true
}

func (m *Model) load(q core.Query, res core.Result) {
	m.q, m.res, m.state, m.scroll = q, res, ready, 0
}

// Scroll moves plain lyrics by half a page (dir -1 up, 1 down). It reports
// whether it handled the key: synced lyrics follow playback and don't scroll.
func (m *Model) Scroll(dir int) bool {
	if !m.On() || m.state != ready || !m.res.Found || m.res.Synced || m.rows == 0 {
		return false
	}
	m.scroll = max(0, min(m.scroll+dir*max(1, m.rows/2), len(m.res.Lines)-m.rows))
	return true
}

var current = lipgloss.NewStyle().Bold(true)

func dim() lipgloss.Style { return lipgloss.NewStyle().Foreground(theme.Current().Muted) }

// View renders the pane into height rows, width cells wide: a blank spacer row
// and the lyrics below it. It is empty when off, without a result, or when
// fewer than 3 rows are free.
func (m *Model) View(width, height, posMs int) string {
	m.rows = 0
	if !m.On() || height < minRows || width <= 0 || (m.state != ready && m.state != failed) {
		return ""
	}
	rows := height - 1
	m.rows = rows
	out := make([]string, rows)
	cur := -1
	switch {
	case m.state == failed || !m.res.Found:
		out[rows/2] = dim().Render("no lyrics")
	case m.res.Synced:
		cur = core.Current(m.res.Lines, posMs)
		for i := range out {
			if idx := cur - rows/2 + i; idx >= 0 && idx < len(m.res.Lines) {
				style := dim()
				if idx == cur {
					style = current
				}
				out[i] = style.Render(textutil.Truncate(m.res.Lines[idx].Text, width))
			}
		}
	default:
		for i := range out {
			if idx := m.scroll + i; idx < len(m.res.Lines) {
				out[i] = dim().Render(textutil.Truncate(m.res.Lines[idx].Text, width))
			}
		}
	}
	for i, l := range out {
		out[i] = lipgloss.PlaceHorizontal(width, lipgloss.Center, l)
	}
	return strings.Repeat(" ", width) + "\n" + strings.Join(out, "\n")
}
