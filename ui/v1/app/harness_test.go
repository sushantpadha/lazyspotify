package app

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rs/zerolog"

	"github.com/dubeyKartikay/lazyspotify/core/cache"
	"github.com/dubeyKartikay/lazyspotify/core/logger"
	coreplayer "github.com/dubeyKartikay/lazyspotify/core/player"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"github.com/dubeyKartikay/lazyspotify/internal/testkit/fakedaemon"
	"github.com/dubeyKartikay/lazyspotify/internal/testkit/fakewebapi"
	"github.com/dubeyKartikay/lazyspotify/librespot"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/visualizer"
)

var update = flag.Bool("update", false, "rewrite testdata/*.golden files")

// cmdTimeout bounds every wait in the harness so a cmd that unexpectedly
// blocks fails the test instead of hanging it.
const cmdTimeout = 5 * time.Second

func TestMain(m *testing.M) {
	// The logger opens its file under the real config dir at package init,
	// before any t.Setenv can run; silence it so tests never write there.
	logger.Log = zerolog.Nop()
	os.Exit(m.Run())
}

// harness drives a Model against a fake daemon and a fake Web API. Cmds run
// synchronously inside Send, except:
//   - tea.Tick cmds (global ticker, spinners, overlays) are dropped: time never advances;
//   - waitForDaemonRestartFailure and waitForDeviceAuth are dropped: they block forever
//     on a daemon-less player;
//   - waitForPlayerEvent runs in the background and its message is consumed by Emit;
//   - the visualizer's readFrame runs in the background and its messages are consumed by Frame.
//
// PATH is emptied so a real cava never runs, unless the test put the fake cava first
// (useFakeCava).
type harness struct {
	t      *testing.T
	m      *Model
	daemon *fakedaemon.Server
	web    *fakewebapi.Server
	events chan tea.Msg // results of the background waitForPlayerEvent cmd
	frames chan tea.Msg // results of the background visualizer readFrame cmds
	// refreshes holds the background waitForPageRefresh results, consumed by Refresh.
	refreshes chan tea.Msg
	// startup holds the requests made during startup, before the harness's Reset.
	startup []fakedaemon.Request
}

func newHarness(t *testing.T, w, h int) *harness {
	t.Helper()
	return newHarnessIn(t, t.TempDir(), w, h)
}

// newHarnessIn uses dir for HOME, config and state, so a second harness on the
// same dir sees what the first one saved.
func newHarnessIn(t *testing.T, dir string, w, h int) *harness {
	t.Helper()
	return newHarnessWith(t, dir, w, h, nil)
}

// newHarnessWith runs setup (if any) just before startup, e.g. to force daemon statuses.
func newHarnessWith(t *testing.T, dir string, w, h int, setup func(*harness)) *harness {
	t.Helper()
	if !strings.HasPrefix(os.Getenv("PATH"), fakeCavaDir(t)+string(os.PathListSeparator)) {
		t.Setenv("PATH", "")
	}
	for env, sub := range map[string]string{
		"HOME":                  "home",
		"XDG_CONFIG_HOME":       "config",
		"XDG_STATE_HOME":        "state",
		"LAZYSPOTIFY_STATE_DIR": "state/lazyspotify",
	} {
		t.Setenv(env, filepath.Join(dir, sub))
	}

	// Never write the real now-playing.json or run the user's hook.
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(dir, "run"))
	cfg := utils.GetConfig()
	if _, err := os.Stat(utils.ConfigPath()); err == nil { // a restart: settings saved by the last run
		if saved, err := utils.LoadConfig(); err == nil {
			cfg = saved
		}
	}
	cfg.Hooks.OnTrackChange = nil
	cfg.Cache.Enabled = cacheInUse // keep the disk cache out of tests that count Web API calls
	if !lyricsInUse {              // keep the lyrics pane (and any fetch) out of tests that don't ask for it
		cfg.Lyrics.Enabled = false
	}
	t.Cleanup(utils.SetConfig(cfg))
	hs := &harness{t: t, daemon: fakedaemon.New(t), web: fakewebapi.New(t), events: make(chan tea.Msg, 1), frames: make(chan tea.Msg, 8), refreshes: make(chan tea.Msg, 1)}
	hs.m = NewModel()
	hs.m.player = coreplayer.NewWithLibrespot(librespot.Connect(context.Background(), hs.daemon.URL()))
	hs.m.spotifyClient = cache.New(hs.web.Client(), func() time.Time { return hs.m.now() })
	t.Cleanup(hs.m.shutdown)

	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	if err := hs.daemon.WaitConnected(ctx); err != nil {
		t.Fatalf("event socket never connected: %v", err)
	}
	hs.Send(tea.WindowSizeMsg{Width: w, Height: h})
	if setup != nil {
		setup(hs)
	}
	// What Init's start cmd returns on success; start() itself is bypassed.
	hs.Send(startupCompleteMsg{})
	if !hs.m.playerReady {
		t.Fatal("player not ready after startup")
	}
	hs.startup = hs.daemon.Requests()
	hs.daemon.Reset()
	return hs
}

// Send runs Update with msg and executes the resulting cmds depth-first.
func (h *harness) Send(msg tea.Msg) {
	h.t.Helper()
	_, cmd := h.m.Update(msg)
	h.run(cmd)
}

func (h *harness) run(cmd tea.Cmd) {
	h.t.Helper()
	if cmd == nil {
		return
	}
	name := runtime.FuncForPC(reflect.ValueOf(cmd).Pointer()).Name()
	switch {
	case strings.Contains(name, "bubbletea/v2.Tick"),
		strings.Contains(name, "waitForDaemonRestartFailure"),
		strings.Contains(name, "waitForDeviceAuth"):
		return
	case strings.Contains(name, "waitForPlayerEvent"):
		go func() { h.events <- cmd() }()
		return
	case strings.Contains(name, "waitForPageRefresh"):
		go func() { h.refreshes <- cmd() }()
		return
	case strings.Contains(name, "readFrame"): // inlining may prefix the caller
		go func() { h.frames <- cmd() }()
		return
	}

	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	var msg tea.Msg
	select {
	case msg = <-done:
	case <-time.After(cmdTimeout):
		h.t.Fatalf("cmd %s did not return within %s", name, cmdTimeout)
	}

	switch msg := msg.(type) {
	case nil, tea.QuitMsg:
		return
	case tea.BatchMsg:
		for _, c := range msg {
			h.run(c)
		}
		return
	}
	// tea.Sequence's message type is unexported; it is a []tea.Cmd too.
	if v := reflect.ValueOf(msg); v.Kind() == reflect.Slice && v.Type().Elem() == reflect.TypeFor[tea.Cmd]() {
		for i := range v.Len() {
			h.run(v.Index(i).Interface().(tea.Cmd))
		}
		return
	}
	h.Send(msg)
}

// Key sends one key press: a single character ("x", "Q", "+"), a named key
// ("enter", "esc", "tab", "space", "up", "down", "left", "right"), or "ctrl+<char>".
func (h *harness) Key(k string) {
	h.t.Helper()
	named := map[string]rune{
		"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab, "space": tea.KeySpace,
		"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
	}
	var key tea.Key
	switch rest, ctrl := strings.CutPrefix(k, "ctrl+"); {
	case ctrl && len([]rune(rest)) == 1:
		key = tea.Key{Code: []rune(rest)[0], Mod: tea.ModCtrl}
	case named[k] != 0:
		key = tea.Key{Code: named[k]}
		if k == "space" {
			key.Text = " "
		}
	case len([]rune(k)) == 1:
		key = tea.Key{Code: []rune(k)[0], Text: k}
	default:
		h.t.Fatalf("harness.Key: unsupported key %q", k)
	}
	h.Send(tea.KeyPressMsg(key))
}

// Emit pushes ev through the fake daemon's websocket and feeds the message the
// model's event-wait cmd produces back into Update.
func (h *harness) Emit(ev models.PlayerEvent) {
	h.t.Helper()
	h.daemon.Emit(ev)
	select {
	case msg := <-h.events:
		h.Send(msg)
	case <-time.After(cmdTimeout):
		h.t.Fatalf("event %s never reached the model", ev.Type)
	}
}

// Frame feeds visualizer messages into Update until one frame has been handled.
func (h *harness) Frame() {
	h.t.Helper()
	for {
		select {
		case msg := <-h.frames:
			h.Send(msg)
			if _, ok := msg.(visualizer.FrameMsg); ok {
				return
			}
		case <-time.After(cmdTimeout):
			h.t.Fatal("no visualizer frame arrived")
		}
	}
}

// fakeCavaDir holds the fake cava script.
func fakeCavaDir(t *testing.T) string {
	dir, err := filepath.Abs(filepath.Join("..", "visualizer", "testdata"))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// useFakeCava puts the fake cava first on PATH for the next harness.
func useFakeCava(t *testing.T) {
	t.Setenv("PATH", fakeCavaDir(t)+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// View returns the rendered screen without ANSI escapes.
func (h *harness) View() string {
	return ansi.Strip(h.m.View().Content)
}

// assertGolden compares got to testdata/<name>.golden; -update rewrites it.
func assertGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden (run with -update to create): %v", err)
	}
	if got != string(want) {
		t.Errorf("%s mismatch (run with -update to accept)\n--- got ---\n%s\n--- want ---\n%s", path, got, want)
	}
}

func testSongEvent() models.PlayerEvent {
	return models.PlayerEvent{Type: models.EventTypeMetadata, Metadata: &models.MetadataEventData{
		URI:         "spotify:track:test",
		Name:        "Test Song",
		ArtistNames: []string{"Test Artist"},
		AlbumName:   "Test Album",
		Duration:    180000,
	}}
}

func TestHarnessShowsEmittedTrack(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	if v := h.View(); !strings.Contains(v, "Test Song") {
		t.Fatalf("view missing title:\n%s", v)
	}
}

func TestMainScreenGolden(t *testing.T) {
	for _, size := range []struct {
		name string
		w, h int
	}{{"main_80x24", 80, 24}, {"main_120x40", 120, 40}} {
		t.Run(size.name, func(t *testing.T) {
			h := newHarness(t, size.w, size.h)
			h.Emit(testSongEvent())
			assertGolden(t, size.name, h.View())
		})
	}
}

func TestHarnessKeyHitsDaemon(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("space")
	reqs := h.daemon.Requests()
	if len(reqs) != 1 || reqs[0].Path != "/player/playpause" {
		t.Fatalf("requests = %+v, want one POST /player/playpause", reqs)
	}
	if !h.m.playing {
		t.Fatal("model not playing after play/pause")
	}
}
