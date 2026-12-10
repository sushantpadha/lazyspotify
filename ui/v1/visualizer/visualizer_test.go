package visualizer

import (
	"os"
	"path/filepath"
	"testing"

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

func TestResizeRestartsWithNewBarCount(t *testing.T) {
	m := withFakeCava(t)
	read := m.Resize(120)
	if f := frame(t, m, func() any { return read() }); len(f.bars) != 60 {
		t.Fatalf("bars = %d, want 60", len(f.bars))
	}
	if m.Resize(60) == nil {
		t.Fatal("no debounce scheduled for a new bar count")
	}
	read, _ = m.Update(restartMsg{seq: m.resizeSeq}, true)
	if f := frame(t, m, func() any { return read() }); len(f.bars) != 30 {
		t.Fatalf("bars after resize = %d, want 30", len(f.bars))
	}
}
