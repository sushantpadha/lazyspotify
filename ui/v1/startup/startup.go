// Package startup is the state and views for waiting on the daemon: the
// "Connecting to Spotify" status and the crash screen.
package startup

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/theme"
)

// HintAfter is how long the wait runs before the doctor hint appears.
const HintAfter = 20 * time.Second

const (
	// ConnectingHint is shown once the wait passes HintAfter.
	ConnectingHint = "still connecting; if this keeps happening run `lazyspotify doctor`"
	crashHint      = "run `lazyspotify doctor` to check your setup"
)

// Status tracks one wait for the daemon. The zero value is idle.
type Status struct {
	waiting bool
	started time.Time
	elapsed time.Duration
	gen     int
	crashed bool
	err     error
	lines   []string
}

// Begin starts the wait.
func (s *Status) Begin(now time.Time) {
	s.waiting, s.crashed, s.started, s.elapsed = true, false, now, 0
}

// Restart begins a new wait and invalidates readiness results from the old one.
func (s *Status) Restart(now time.Time) {
	s.gen++
	s.Begin(now)
}

// Gen identifies the current wait; readiness results from an older one are stale.
func (s *Status) Gen() int { return s.gen }

// Tick refreshes the elapsed time; call it from the app tick.
func (s *Status) Tick(now time.Time) {
	if s.waiting {
		s.elapsed = now.Sub(s.started)
	}
}

// Ready ends the wait.
func (s *Status) Ready() { s.waiting, s.crashed = false, false }

// Crash ends the wait with the daemon's exit error and last stderr lines.
func (s *Status) Crash(err error, lines []string) {
	s.waiting, s.crashed, s.err, s.lines = false, true, err, lines
}

func (s *Status) Waiting() bool { return s.waiting }
func (s *Status) Crashed() bool { return s.crashed }

// View renders the connecting or crash screen in a w x h box.
func (s *Status) View(w, h int) string {
	muted := lipgloss.NewStyle().Foreground(theme.Current().Muted)
	var rows []string
	if s.crashed {
		rows = append(rows, lipgloss.NewStyle().Bold(true).Foreground(theme.Current().Error).Render("The Spotify daemon stopped"))
		if s.err != nil {
			rows = append(rows, "", fmt.Sprint(s.err))
		}
		tail := []string{"", crashHint, "", muted.Render("r restart · q quit")}
		// Keep the newest stderr lines that fit; the rest of the screen is fixed.
		room := h - strings.Count(strings.Join(append(append([]string{}, rows...), tail...), "\n"), "\n") - 2
		lines := s.lines
		if room < len(lines) {
			lines = lines[len(lines)-max(room, 0):]
		}
		if len(lines) > 0 {
			rows = append(rows, "", muted.Render(strings.Join(lines, "\n")))
		}
		rows = append(rows, tail...)
	} else {
		rows = append(rows, fmt.Sprintf("Connecting to Spotify… %ds", int(s.elapsed.Seconds())))
		if s.elapsed >= HintAfter {
			rows = append(rows, "", muted.Render(ConnectingHint))
		}
	}
	content := lipgloss.JoinVertical(lipgloss.Left, rows...)
	if s.crashed && w > 4 {
		content = lipgloss.NewStyle().MaxWidth(w - 4).Render(content)
	}
	return lipgloss.NewStyle().Width(w).Height(h).Align(lipgloss.Center, lipgloss.Center).Render(content)
}
