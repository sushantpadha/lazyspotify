package app

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/core/logger"
)

type daemonRestartedMsg struct{ err error }

// daemonCrashed shows the crash screen instead of quitting.
func (m *Model) daemonCrashed(msg daemonRestartErrMsg) tea.Cmd {
	logger.Log.Error().Err(msg.err).Msg("daemon exited and could not be restarted")
	m.playerReady = false
	m.startup.Crash(msg.err, msg.lines)
	return nil
}

// handleCrashInput owns the keyboard while the crash screen is up: r restarts
// the daemon, q quits, everything else is swallowed.
func (m *Model) handleCrashInput(msg tea.Msg) (tea.Cmd, bool) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok || !m.startup.Crashed() {
		return nil, false
	}
	switch k.String() {
	case "q":
		return tea.Quit, true
	case "ctrl+c":
		return nil, false
	case "r":
		m.startup.Restart(m.clock())
		return func() tea.Msg { return daemonRestartedMsg{err: m.player.RestartDaemon(context.Background())} }, true
	}
	return nil, true
}

// daemonRestarted returns to the readiness wait, or back to the crash screen.
func (m *Model) daemonRestarted(msg daemonRestartedMsg) tea.Cmd {
	if msg.err != nil {
		m.startup.Crash(msg.err, m.player.DaemonStderr())
		return nil
	}
	return tea.Batch(m.waitForPlayerReady(), m.waitForDaemonRestartFailure(), m.waitForDeviceAuth())
}
