package visualizer

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// groupMembers lists live (non-zombie) PIDs in process group pgid.
func groupMembers(pgid int) []string {
	stats, _ := filepath.Glob("/proc/[0-9]*/stat")
	var pids []string
	for _, p := range stats {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		// Fields after "(comm)": state ppid pgrp ...
		f := strings.Fields(string(raw[strings.LastIndexByte(string(raw), ')')+1:]))
		if len(f) > 2 && f[0] != "Z" && f[2] == strconv.Itoa(pgid) {
			pids = append(pids, filepath.Base(filepath.Dir(p)))
		}
	}
	return pids
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !cond(); {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestStopKillsProcessGroup(t *testing.T) {
	m := withFakeCava(t)
	frame(t, m, play(m, 120))
	pgid := m.proc.cmd.Process.Pid
	waitFor(t, "fake cava's child", func() bool { return len(groupMembers(pgid)) >= 2 })

	m.Stop()
	waitFor(t, "process group to die", func() bool { return len(groupMembers(pgid)) == 0 })
}

func TestPauseOrHideFreezesAndStopsCava(t *testing.T) {
	m := withFakeCava(t)
	frame(t, m, play(m, 120))
	shown := m.View(120, 2)

	for _, tc := range []struct {
		name string
		stop func() tea.Cmd
	}{
		{"paused", func() tea.Cmd { return m.SetPlaying(false) }},
		{"hidden", func() tea.Cmd { m.View(120, 1); return m.SetPlaying(true) }},
	} {
		pgid := m.proc.cmd.Process.Pid
		if tc.stop() != nil {
			t.Fatalf("%s: stopping returned a cmd", tc.name)
		}
		if m.proc != nil || len(groupMembers(pgid)) != 0 {
			t.Fatalf("%s: cava still running", tc.name)
		}
		if got := m.View(120, 2); got != shown {
			t.Fatalf("%s: strip not frozen:\n%s\nwas:\n%s", tc.name, got, shown)
		}
		read := m.SetPlaying(true) // playing and shown again
		if read == nil || m.proc == nil {
			t.Fatalf("%s: cava not restarted", tc.name)
		}
		frame(t, m, func() any { return read() })
		shown = m.View(120, 2)
	}
}
