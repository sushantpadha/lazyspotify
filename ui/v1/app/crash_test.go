package app

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func crashMsg() daemonRestartErrMsg {
	lines := make([]string, 20)
	for i := range lines {
		lines[i] = fmt.Sprintf("daemon log line %02d", i+1)
	}
	return daemonRestartErrMsg{err: errors.New("librespot daemon exited: exit status 1"), lines: lines}
}

func TestCrashScreenGolden(t *testing.T) {
	h := newHarness(t, 100, 40)
	h.Send(crashMsg())
	v := h.View()
	for _, want := range []string{"daemon log line 01", "daemon log line 20", "lazyspotify doctor", "r restart · q quit"} {
		if !strings.Contains(v, want) {
			t.Fatalf("crash view missing %q:\n%s", want, v)
		}
	}
	assertGolden(t, "crash_100x40", v)
}

func TestCrashQuits(t *testing.T) {
	h := newHarness(t, 100, 40)
	h.Send(crashMsg())
	if _, cmd := h.m.Update(tea.KeyPressMsg(tea.Key{Code: 'q', Text: "q"})); cmd == nil {
		t.Fatal("q returned no cmd")
	} else if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q did not quit")
	}
}

func TestCrashRestartReturnsToReadinessWait(t *testing.T) {
	h := newHarness(t, 100, 40)
	clk := useFakeClock(t, h)
	h.Send(crashMsg())
	h.Key("x") // other keys do nothing
	if !h.m.startup.Crashed() {
		t.Fatal("stray key left the crash screen")
	}

	_, cmd := h.m.Update(tea.KeyPressMsg(tea.Key{Code: 'r', Text: "r"}))
	if v := h.View(); !strings.Contains(v, "Connecting to Spotify… 0s") || strings.Contains(v, "lazyspotify doctor") {
		t.Fatalf("after r, want the readiness wait at 0 s:\n%s", v)
	}
	h.listen(clk, 19*time.Second)
	if v := h.View(); !strings.Contains(v, "Connecting to Spotify… 19s") || strings.Contains(v, "lazyspotify doctor") {
		t.Fatalf("want no hint at 19 s:\n%s", v)
	}
	h.listen(clk, time.Second)
	if v := h.View(); !strings.Contains(v, "Connecting to Spotify… 20s") || !strings.Contains(v, "run `lazyspotify doctor`") {
		t.Fatalf("hint missing at 20 s:\n%s", v)
	}

	h.run(cmd) // restart, then the daemon answers ready
	if h.View() == "" || h.m.startup.Waiting() || h.m.startup.Crashed() || !h.m.playerReady {
		t.Fatalf("player not back after restart:\n%s", h.View())
	}
}

func TestStaleReadinessIgnoredAfterRestart(t *testing.T) {
	h := newHarness(t, 100, 40)
	h.Send(crashMsg())
	h.m.Update(tea.KeyPressMsg(tea.Key{Code: 'r', Text: "r"}))
	h.Send(playerReadyErrMsg{err: errors.New("context canceled")}) // from the old wait
	if h.m.fatalErr != nil {
		t.Fatalf("stale readiness error is fatal: %v", h.m.fatalErr)
	}
}

func TestCrashFitsSmallTerminal(t *testing.T) {
	h := newHarness(t, 80, 24)
	h.Send(crashMsg())
	v := h.View()
	for _, want := range []string{"The Spotify daemon stopped", "daemon log line 20", "lazyspotify doctor", "r restart · q quit"} {
		if !strings.Contains(v, want) {
			t.Fatalf("80x24 crash view missing %q:\n%s", want, v)
		}
	}
	if n := strings.Count(v, "\n") + 1; n > 24 {
		t.Fatalf("crash view is %d rows, want <= 24", n)
	}
}
