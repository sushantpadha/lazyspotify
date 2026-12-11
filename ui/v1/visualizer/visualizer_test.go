package visualizer

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

func TestMain(m *testing.M) {
	logger.Log = zerolog.Nop()
	os.Exit(m.Run())
}

// withFakeCava returns a Model running the fake cava from testdata.
func withFakeCava(t *testing.T) *Model {
	t.Helper()
	dir, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
	cfg := utils.GetConfig()
	cfg.Visualizer.Enabled, cfg.Visualizer.FPS = true, 20
	t.Cleanup(utils.SetConfig(cfg))
	m := New()
	t.Cleanup(m.Stop)
	return m
}

func frame(t *testing.T, m *Model, read func() any) FrameMsg {
	t.Helper()
	msg, ok := read().(FrameMsg)
	if !ok {
		t.Fatalf("got %T, want FrameMsg", msg)
	}
	m.Update(msg, true)
	return msg
}

// play sizes m and starts cava as playback starts.
func play(m *Model, width int) func() any {
	m.Resize(width)
	read := m.SetPlaying(true)
	return func() any { return read() }
}

func TestResizeRestartsWithNewBarCount(t *testing.T) {
	m := withFakeCava(t)
	read := play(m, 120)
	if f := frame(t, m, read); len(f.bars) != 60 {
		t.Fatalf("bars = %d, want 60", len(f.bars))
	}
	if m.Resize(60) == nil {
		t.Fatal("no debounce scheduled for a new bar count")
	}
	next, _ := m.Update(restartMsg{seq: m.resizeSeq}, true)
	if f := frame(t, m, func() any { return next() }); len(f.bars) != 30 {
		t.Fatalf("bars after resize = %d, want 30", len(f.bars))
	}
}

// A cava that sends a different bar count than asked must not be restarted on
// every resize.
func TestResizeComparesRequestedBarCount(t *testing.T) {
	t.Setenv("FAKE_CAVA_BARS", "10")
	m := withFakeCava(t)
	if f := frame(t, m, play(m, 120)); len(f.bars) != 10 {
		t.Fatalf("bars = %d, want the fake's 10", len(f.bars))
	}
	if m.Resize(121) != nil {
		t.Fatal("restart scheduled although the requested bar count is unchanged")
	}
}

// Stop must not race a readFrame blocked on cava's output: the read ends
// with stoppedMsg once cava is killed.
func TestStopWhileReading(t *testing.T) {
	m := withFakeCava(t)
	read := play(m, 120)
	frame(t, m, read)
	frame(t, m, read) // the fake idles after its second frame
	got := make(chan any, 1)
	go func() { got <- read() }()
	m.Stop()
	select {
	case msg := <-got:
		if _, ok := msg.(stoppedMsg); !ok {
			t.Fatalf("got %T, want stoppedMsg", msg)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("blocked read never returned after Stop")
	}
}
