package app

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/core/ticker"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/overlay"
)

// --- notice ---

func TestNoticeShowsThenSongReturns(t *testing.T) {
	h := newHarness(t, 120, 40)
	clk := useFakeClock(t, h)
	h.Emit(testSongEvent())

	h.m.showNotice("Queued: Some Album")
	if v := h.View(); !strings.Contains(v, "Queued: Some Album") || strings.Contains(v, "Test Song") {
		t.Fatalf("notice not shown:\n%s", v)
	}

	h.listen(clk, noticeDuration-time.Second)
	if v := h.View(); !strings.Contains(v, "Queued: Some Album") {
		t.Fatalf("notice gone early:\n%s", v)
	}
	h.listen(clk, time.Second)
	if v := h.View(); strings.Contains(v, "Queued: Some Album") || !strings.Contains(v, "Test Song") {
		t.Fatalf("song did not return:\n%s", v)
	}
}

func TestNoticeWithoutSongReturnsToIdleBanner(t *testing.T) {
	h := newHarness(t, 120, 40)
	clk := useFakeClock(t, h)
	h.m.showNotice("Can't queue an artist")
	h.listen(clk, noticeDuration)
	if v := h.View(); strings.Contains(v, "Can't queue") || !strings.Contains(v, "cutest terminal") {
		t.Fatalf("idle banner did not return:\n%s", v)
	}
}

func TestActionErrorsAreNotices(t *testing.T) {
	h := newHarness(t, 120, 40)
	clk := useFakeClock(t, h)
	h.Emit(testSongEvent())
	h.Send(transportErrMsg{err: errTest, action: "Failed to seek"})
	if v := h.View(); !strings.Contains(v, "Failed to seek: boom") {
		t.Fatalf("error not shown:\n%s", v)
	}
	h.listen(clk, noticeDuration)
	if v := h.View(); strings.Contains(v, "Failed to seek") {
		t.Fatalf("error stayed:\n%s", v)
	}
}

type testErr string

func (e testErr) Error() string { return string(e) }

const errTest = testErr("boom")

// --- target ---

func TestTargetIsPlayingTrackWhenPanelClosed(t *testing.T) {
	h := newHarness(t, 120, 40)
	if _, ok := h.m.target(); ok {
		t.Fatal("target with nothing playing")
	}
	h.Emit(testSongEvent())
	got, ok := h.m.target()
	if !ok || got.FromRow || !got.IsTrack() || got.Entity.ID != "spotify:track:test" || got.Entity.Name != "Test Song" {
		t.Fatalf("target = %+v, %v", got, ok)
	}
}

func TestTargetIsSelectedRowWhenPanelOpen(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Key("P") // Playlists panel first

	got, ok := h.m.target()
	if !ok || !got.FromRow || got.Kind != common.Playlists || got.IsTrack() || got.Entity.ID != "spotify:playlist:pl01" {
		t.Fatalf("playlist target = %+v, %v", got, ok)
	}

	h.Key("tab") // Tracks
	got, ok = h.m.target()
	if !ok || got.Kind != common.Tracks || !got.IsTrack() || got.Entity.ID != "spotify:track:saved01" || got.Entity.Name != "Track 01" {
		t.Fatalf("track target = %+v, %v", got, ok)
	}

	h.Key("tab") // Albums
	got, _ = h.m.target()
	if got.Kind != common.Albums || got.Entity.ID != "spotify:album:al01" {
		t.Fatalf("album target = %+v", got)
	}

	h.Key("tab") // Artists
	got, _ = h.m.target()
	if got.Kind != common.Artists {
		t.Fatalf("artist target = %+v", got)
	}
}

func TestTargetInRecentResolvesRows(t *testing.T) {
	h := newHarness(t, 120, 40)
	clk := useFakeClock(t, h)
	h.Emit(trackMeta("spotify:track:r1", "Recent Song", "spotify:album:al9"))
	h.Send(playingEvent2())
	h.listen(clk, 40*time.Second)
	h.openRecent()

	got, ok := h.m.target()
	if !ok || got.Kind != common.Tracks || got.Entity.ID != "spotify:track:r1" {
		t.Fatalf("recent track target = %+v, %v", got, ok)
	}

	h.Key("R") // contexts view
	got, ok = h.m.target()
	if !ok || got.Kind != common.Albums || got.Entity.ID != "spotify:album:al9" {
		t.Fatalf("recent context target = %+v, %v", got, ok)
	}
}

func playingEvent2() tea.Msg {
	return playerEventMsg{event: models.PlayerEvent{Type: models.EventTypePlaying, Playing: &models.PlayingEventData{}}}
}

func TestTextInputFocusedWhileSearching(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("P")
	if h.m.textInputFocused() {
		t.Fatal("focused before search")
	}
	h.Key("/")
	if !h.m.textInputFocused() {
		t.Fatal("not focused while searching")
	}
	h.Key("esc")
	if h.m.textInputFocused() {
		t.Fatal("still focused after esc")
	}
}

// --- overlay ---

func testOverlay() *overlay.Model {
	return overlay.New(overlay.Config{ID: "test", Title: "Queue", Hint: "enter jump  x remove  esc close"}, overlay.Section{
		Header: "Next up", Rows: []overlay.Row{{ID: "q1", Label: "Song One — Artist"}, {ID: "q2", Label: "Song Two — Artist"}},
	})
}

func TestOverlayTakesAllKeysAndCloses(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.m.openOverlay(testOverlay())

	h.Key("space") // would be play/pause
	h.Key("s")     // would be shuffle
	h.Key("P")     // would open the panel
	if reqs := h.daemon.Requests(); len(reqs) != 0 {
		t.Fatalf("keys leaked to the app: %+v", reqs)
	}
	if h.m.mediaCenter.IsOpen() {
		t.Fatal("panel opened under the overlay")
	}

	h.Key("esc")
	if h.m.overlay != nil {
		t.Fatal("esc did not close the overlay")
	}
	h.Key("space")
	if reqs := h.daemon.Requests(); len(reqs) != 1 || reqs[0].Path != "/player/playpause" {
		t.Fatalf("app keys dead after close: %+v", reqs)
	}
}

func TestOverlayCtrlCStillQuits(t *testing.T) {
	m := NewModel()
	m.openOverlay(testOverlay())
	_, cmd := m.Update(tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	if cmd == nil {
		t.Fatal("no cmd")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("ctrl+c did not quit while the overlay was open")
	}
}

func TestOverlayMsgsReachFeatures(t *testing.T) {
	h := newHarness(t, 120, 40)
	f := &probeFeature{}
	h.m.features = append([]feature{f}, h.m.features...) // first, so it sees r before repeatFeature
	h.m.openOverlay(testOverlay())

	h.Key("down")
	h.Key("enter")
	h.Key("x")
	if len(f.msgs) != 2 {
		t.Fatalf("feature msgs = %#v", f.msgs)
	}
	if sel, ok := f.msgs[0].(overlay.SelectMsg); !ok || sel.Overlay != "test" || sel.Row.ID != "q2" {
		t.Fatalf("select = %#v", f.msgs[0])
	}
	if rm, ok := f.msgs[1].(overlay.RemoveMsg); !ok || rm.Row.ID != "q2" {
		t.Fatalf("remove = %#v", f.msgs[1])
	}
	if h.m.overlay == nil {
		t.Fatal("select/remove must not close the overlay; the feature decides")
	}
	h.Key("esc")
	if _, ok := f.msgs[len(f.msgs)-1].(overlay.CloseMsg); !ok || h.m.overlay != nil {
		t.Fatalf("close not delivered / overlay open: %#v", f.msgs)
	}
}

func TestOverlayGolden(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.m.openOverlay(testOverlay())
	h.Key("down")
	v := h.View()
	if !strings.Contains(v, "Test Song") {
		t.Fatalf("overlay should leave the app visible around it:\n%s", v)
	}
	assertGolden(t, "overlay_120x40", v)
}

// --- features seam ---

// probeFeature records what the app hands to features.
type probeFeature struct {
	noFeature
	keys   []string
	msgs   []tea.Msg
	readys int
	events []models.EventType
}

func (f *probeFeature) key(_ *Model, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	f.keys = append(f.keys, msg.String())
	return nil, msg.String() == "r"
}
func (f *probeFeature) msg(_ *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg.(type) {
	case overlay.SelectMsg, overlay.RemoveMsg, overlay.CloseMsg:
		f.msgs = append(f.msgs, msg)
		return nil, true
	}
	return nil, false
}
func (f *probeFeature) ready(*Model) tea.Cmd { f.readys++; return nil }
func (f *probeFeature) event(_ *Model, ev models.PlayerEvent) tea.Cmd {
	f.events = append(f.events, ev.Type)
	return nil
}

func TestFeatureHooks(t *testing.T) {
	h := newHarness(t, 120, 40)
	f := &probeFeature{}
	h.m.features = append([]feature{f}, h.m.features...) // first, so it sees r before repeatFeature

	h.Key("r")
	h.Key("space") // reaches the feature, which does not claim it, then the transport
	if got := strings.Join(f.keys, ","); got != "r,space" {
		t.Fatalf("keys = %s", got)
	}
	if reqs := h.daemon.Requests(); len(reqs) != 1 || reqs[0].Path != "/player/playpause" {
		t.Fatalf("a claimed key must not reach the transport, an unclaimed one must: %+v", reqs)
	}

	h.Emit(testSongEvent())
	if len(f.events) != 1 || f.events[0] != models.EventTypeMetadata {
		t.Fatalf("events = %v", f.events)
	}
	h.Send(playerReadyMsg{})
	if f.readys != 1 {
		t.Fatalf("readys = %d", f.readys)
	}
}

func TestFeatureKeysSkippedWhileSearching(t *testing.T) {
	h := newHarness(t, 120, 40)
	f := &probeFeature{}
	h.m.features = append([]feature{f}, h.m.features...) // first, so it sees r before repeatFeature
	h.Key("P")
	h.Key("/")
	f.keys = nil
	h.Key("r")
	h.Key("a")
	if len(f.keys) != 0 {
		t.Fatalf("feature saw keys typed into search: %v", f.keys)
	}
	h.Key("esc") // ends the input: not a feature key
	h.Key("r")
	if len(f.keys) != 1 || f.keys[0] != "r" {
		t.Fatalf("feature keys after search = %v", f.keys)
	}
}

func TestTickAfterNoticeKeepsTickingFine(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Send(ticker.TickMsg{}) // no notice, no song: nothing to restore, no panic
}
