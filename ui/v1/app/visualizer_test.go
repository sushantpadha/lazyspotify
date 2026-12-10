package app

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

const barRunes = "▁▂▃▄▅▆▇█"

func playing() models.PlayerEvent { return models.PlayerEvent{Type: models.EventTypePlaying} }

func TestVisualizerGolden(t *testing.T) {
	useFakeCava(t)
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Emit(playing())
	h.Frame()
	assertGolden(t, "visualizer_120x40", h.View())
}

func TestVisualizerFreezesWhilePaused(t *testing.T) {
	useFakeCava(t)
	h := newHarness(t, 120, 40)
	h.Emit(playing())
	h.Frame()
	first := strip(h.View())
	h.Emit(models.PlayerEvent{Type: models.EventTypePaused})
	if n := cavaChildren(t); n != 0 {
		t.Fatalf("%d cava processes left while paused", n)
	}
	if got := strip(h.View()); got != first {
		t.Fatalf("strip changed while paused:\n%s\nwas:\n%s", got, first)
	}
	h.Emit(playing())
	if n := cavaChildren(t); n != 1 {
		t.Fatalf("%d cava processes after resuming, want 1", n)
	}
	h.Frame()
}

// cavaChildren counts live cava processes started by this test binary.
func cavaChildren(t *testing.T) int {
	t.Helper()
	stats, err := filepath.Glob("/proc/[0-9]*/stat")
	if err != nil || len(stats) == 0 {
		t.Skip("needs /proc")
	}
	n := 0
	for _, p := range stats {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		s := string(raw)
		comm := s[strings.IndexByte(s, '(')+1 : strings.LastIndexByte(s, ')')]
		// Fields after "(comm)": state ppid ...
		f := strings.Fields(s[strings.LastIndexByte(s, ')')+1:])
		if comm == "cava" && len(f) > 1 && f[0] != "Z" && f[1] == strconv.Itoa(os.Getpid()) {
			n++
		}
	}
	return n
}

// strip returns the two rows above the help line.
func strip(view string) string {
	lines := strings.Split(view, "\n")
	return strings.Join(lines[len(lines)-3:len(lines)-1], "\n")
}

func TestVisualizerToggleSurvivesRestart(t *testing.T) {
	useFakeCava(t)
	dir := t.TempDir()

	h := newHarnessIn(t, dir, 120, 40)
	h.Emit(playing())
	h.Frame()
	if !strings.ContainsAny(h.View(), barRunes) {
		t.Fatal("no strip while on")
	}
	h.Key("v")
	if strings.ContainsAny(h.View(), barRunes) {
		t.Fatal("strip still drawn after toggling off")
	}
	h.m.shutdown()

	h = newHarnessIn(t, dir, 120, 40)
	if h.m.visualizer.On() {
		t.Fatal("off choice not restored")
	}
	h.Key("v")
	h.m.shutdown()

	h = newHarnessIn(t, dir, 120, 40)
	if !h.m.visualizer.On() {
		t.Fatal("on choice not restored")
	}
	h.Emit(playing())
	h.Frame()
	if !strings.ContainsAny(h.View(), barRunes) {
		t.Fatal("no strip after restoring on")
	}
}

func TestVisualizerMissingCava(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(playing())
	h.Key("?")
	v := h.View()
	if strings.ContainsAny(v, barRunes) {
		t.Fatalf("strip drawn without cava:\n%s", v)
	}
	if !strings.Contains(v, "v visualizer (install cava)") {
		t.Fatalf("help missing install hint:\n%s", v)
	}
}
