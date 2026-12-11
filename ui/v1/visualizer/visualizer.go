// Package visualizer runs cava in raw ascii mode and renders its bars as a
// two-row strip.
package visualizer

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/theme"

	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/core/state"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

const (
	stateFile = "visualizer.json"
	maxBars   = 64
	maxLevel  = 16 // two rows of 8 eighth-blocks
	rows      = 2
	debounce  = 250 * time.Millisecond
)

var blocks = []rune("▁▂▃▄▅▆▇█")

// FrameMsg is one frame of bar heights (0..16) read from cava.
type FrameMsg struct {
	gen  int
	bars []int
}

// stoppedMsg means cava's output ended.
type stoppedMsg struct {
	gen int
	err error
}

// restartMsg fires after the resize debounce.
type restartMsg struct{ seq int }

type saved struct {
	Off bool `json:"off"`
}

type process struct {
	cmd    *exec.Cmd
	pipe   *os.File // read end of cava's stdout; ours, so Wait never closes it under a Scan
	out    *bufio.Scanner
	config string
}

type Model struct {
	available bool // config allows it and cava is on PATH
	on        bool // user toggle
	width     int
	bars      []int // last frame; kept while cava is stopped so the strip freezes
	wantBars  int   // bar count cava was started with
	gen       int   // bumps on every start/stop so stale frames are dropped
	resizeSeq int
	proc      *process
	playing   bool
	hidden    bool // the last View had no room for the strip
	failed    bool // cava exited or failed to start; no restart until toggled
}

// New reads config and the saved toggle. Missing cava logs once and leaves
// the visualizer off.
func New() *Model {
	if !utils.GetConfig().Visualizer.Enabled {
		return &Model{}
	}
	if _, err := exec.LookPath("cava"); err != nil {
		logger.Log.Info().Msg("cava not found on PATH; visualizer off")
		return &Model{}
	}
	s, err := state.Load[saved](stateFile)
	if err != nil {
		logger.Log.Warn().Err(err).Msg("failed to load visualizer state")
	}
	return &Model{available: true, on: !s.Off}
}

// On reports whether the strip is enabled and cava is available.
func (m *Model) On() bool { return m.available && m.on }

// HelpBinding adjusts the toggle's help entry: hidden when disabled by
// config, an install hint when cava is missing.
func (m *Model) HelpBinding(b key.Binding) key.Binding {
	switch {
	case !utils.GetConfig().Visualizer.Enabled:
		b.SetEnabled(false)
	case !m.available:
		b.SetHelp(b.Help().Key, "visualizer (install cava)")
	}
	return b
}

// Toggle flips the strip on or off and persists the choice.
func (m *Model) Toggle() tea.Cmd {
	if !m.available {
		return nil
	}
	m.on = !m.on
	if err := state.Save(stateFile, saved{Off: !m.on}); err != nil {
		logger.Log.Warn().Err(err).Msg("failed to save visualizer state")
	}
	if !m.on {
		m.Stop()
		return nil
	}
	m.failed = false
	return m.sync()
}

// SetPlaying runs cava only while playing and the strip is shown (as of the
// last View); otherwise it stops cava and the strip freezes on its last frame.
// Call it after every Update.
func (m *Model) SetPlaying(playing bool) tea.Cmd {
	m.playing = playing
	return m.sync()
}

func (m *Model) sync() tea.Cmd {
	want := m.On() && m.playing && !m.hidden && !m.failed
	switch {
	case want && m.proc == nil:
		return m.start()
	case !want && m.proc != nil:
		m.kill()
	}
	return nil
}

// Resize starts cava on the first size and restarts it, debounced, when the
// bar count changes.
func (m *Model) Resize(width int) tea.Cmd {
	m.width = width
	if m.proc == nil {
		return m.sync()
	}
	if barCount(width) == m.wantBars {
		return nil
	}
	m.resizeSeq++
	seq := m.resizeSeq
	return tea.Tick(debounce, func(time.Time) tea.Msg { return restartMsg{seq: seq} })
}

// Update handles the package's own messages. Frames arriving while paused
// are dropped so the strip freezes.
func (m *Model) Update(msg tea.Msg, playing bool) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case FrameMsg:
		if msg.gen != m.gen || m.proc == nil {
			return nil, true
		}
		if playing {
			m.bars = msg.bars
		}
		return readFrame(m.proc, m.gen), true
	case stoppedMsg:
		if msg.gen == m.gen && m.proc != nil {
			logger.Log.Warn().Err(msg.err).Msg("cava exited; visualizer stopped")
			m.Stop()
			m.failed = true
		}
		return nil, true
	case restartMsg:
		if msg.seq != m.resizeSeq || m.proc == nil {
			return nil, true
		}
		m.kill()
		return m.start(), true
	}
	return nil, false
}

// View renders the strip centered in width, or "" when off or when fewer
// than two rows are free. It records whether the strip had room, for
// SetPlaying.
func (m *Model) View(width, freeRows int) string {
	m.hidden = freeRows < rows
	if !m.On() || len(m.bars) == 0 || m.hidden {
		return ""
	}
	top := make([]string, len(m.bars))
	bottom := make([]string, len(m.bars))
	for i, h := range m.bars {
		top[i], bottom[i] = " ", " "
		if h > 8 {
			top[i] = string(blocks[h-9])
		}
		if h > 0 {
			bottom[i] = string(blocks[min(h, 8)-1])
		}
	}
	strip := strings.Join(top, " ") + "\n" + strings.Join(bottom, " ")
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Foreground(theme.Current().Viz).Render(strip)
}

// Stop kills cava's process group, waits for it and clears the strip. Safe
// to call repeatedly.
func (m *Model) Stop() {
	m.kill()
	m.bars = nil
}

// kill stops cava but keeps the last frame.
func (m *Model) kill() {
	m.gen++
	p := m.proc
	m.proc = nil
	if p == nil {
		return
	}
	kill(p.cmd)
	_ = p.cmd.Wait()
	_ = p.pipe.Close() // unblocks a readFrame still in Scan
	_ = os.Remove(p.config)
}

func (m *Model) start() tea.Cmd {
	n := barCount(m.width)
	if n == 0 {
		return nil
	}
	m.gen++
	p, err := startCava(n, utils.GetConfig().Visualizer.FPS)
	if err != nil {
		logger.Log.Warn().Err(err).Msg("failed to start cava")
		m.failed = true
		return nil
	}
	m.proc, m.wantBars = p, n
	if len(m.bars) != n {
		m.bars = make([]int, n)
	}
	return readFrame(p, m.gen)
}

func barCount(width int) int { return min(width/2, maxBars) }

func startCava(bars, fps int) (*process, error) {
	f, err := os.CreateTemp("", "lazyspotify-cava-*.conf")
	if err != nil {
		return nil, err
	}
	_, err = fmt.Fprintf(f, "[general]\nbars = %d\nframerate = %d\n\n[output]\nmethod = raw\nraw_target = /dev/stdout\ndata_format = ascii\nascii_max_range = %d\nbar_delimiter = 59\nframe_delimiter = 10\n", bars, fps, maxLevel)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return nil, err
	}

	cmd := exec.Command("cava", "-p", f.Name())
	setProcAttr(cmd)
	// An os.Pipe rather than StdoutPipe: Wait would close StdoutPipe's reader
	// while readFrame may still be scanning it, which os/exec forbids.
	r, w, err := os.Pipe()
	if err == nil {
		cmd.Stdout = w
		err = cmd.Start()
		_ = w.Close()
		if err != nil {
			_ = r.Close()
		}
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return nil, err
	}
	return &process{cmd: cmd, pipe: r, out: bufio.NewScanner(r), config: f.Name()}, nil
}

// readFrame blocks until cava prints the next frame line.
func readFrame(p *process, gen int) tea.Cmd {
	return func() tea.Msg {
		if !p.out.Scan() {
			err := p.out.Err()
			if err == nil {
				err = io.EOF
			}
			return stoppedMsg{gen: gen, err: err}
		}
		return FrameMsg{gen: gen, bars: parseFrame(p.out.Text())}
	}
}

// parseFrame turns "3;0;16;" into [3 0 16], clamping to 0..maxLevel.
func parseFrame(line string) []int {
	fields := strings.Split(strings.TrimSuffix(strings.TrimSpace(line), ";"), ";")
	bars := make([]int, 0, len(fields))
	for _, f := range fields {
		v, _ := strconv.Atoi(f)
		bars = append(bars, min(max(v, 0), maxLevel))
	}
	return bars
}
