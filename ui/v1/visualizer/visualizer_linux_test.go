package visualizer

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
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
	read := m.Resize(120)
	frame(t, m, func() any { return read() })
	pgid := m.proc.cmd.Process.Pid
	waitFor(t, "fake cava's child", func() bool { return len(groupMembers(pgid)) >= 2 })

	m.Stop()
	waitFor(t, "process group to die", func() bool { return len(groupMembers(pgid)) == 0 })
}
