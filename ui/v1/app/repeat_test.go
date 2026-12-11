package app

import (
	"strings"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

func repeatRequests(h *harness) []string {
	var out []string
	for _, r := range h.daemon.Requests() {
		if strings.HasPrefix(r.Path, "/player/repeat") {
			out = append(out, r.Path+" "+strings.TrimSpace(string(r.Raw)))
		}
	}
	return out
}

func TestRepeatCyclesOffContextTrackOff(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Emit(models.PlayerEvent{Type: models.EventTypePlaying, Playing: &models.PlayingEventData{}})

	h.Key("r")
	h.Key("r")
	h.Key("r")
	assertRequests(t, "repeat requests", repeatRequests(h), []string{
		`/player/repeat_context {"repeat_context":true}`,
		`/player/repeat_track {"repeat_track":true}`,
		`/player/repeat_track {"repeat_track":false}`,
		`/player/repeat_context {"repeat_context":false}`,
	})
	if st := h.daemon.PlayerStatus(); st.RepeatContext || st.RepeatTrack {
		t.Fatalf("daemon not back to off: %+v", st)
	}
}

func TestRepeatInitialStateFromStatus(t *testing.T) {
	h := newHarnessWith(t, t.TempDir(), 120, 40, func(h *harness) {
		h.daemon.SetPlayerStatus(models.Status{RepeatContext: true, RepeatTrack: true})
	})
	h.Emit(testSongEvent())
	h.Emit(models.PlayerEvent{Type: models.EventTypePlaying, Playing: &models.PlayingEventData{}})
	if v := h.View(); !strings.Contains(v, "⟳1") {
		t.Fatalf("no ⟳1 after status:\n%s", v)
	}
	// from "one" the next press turns repeat off
	h.Key("r")
	assertRequests(t, "repeat requests", repeatRequests(h), []string{
		`/player/repeat_track {"repeat_track":false}`,
		`/player/repeat_context {"repeat_context":false}`,
	})
}

func TestRepeatFollowsEventsAndIndicator(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Emit(models.PlayerEvent{Type: models.EventTypePlaying, Playing: &models.PlayingEventData{}})
	h.Emit(models.PlayerEvent{Type: models.EventTypeRepeatContext, Repeat: &models.RepeatEventData{Value: true}})
	if v := h.View(); !strings.Contains(v, "⟳") || strings.Contains(v, "⟳1") {
		t.Fatalf("want ⟳ only:\n%s", v)
	}
	h.Emit(models.PlayerEvent{Type: models.EventTypeRepeatTrack, Repeat: &models.RepeatEventData{Value: true}})
	if v := h.View(); !strings.Contains(v, "⟳1") {
		t.Fatalf("want ⟳1:\n%s", v)
	}
	assertGolden(t, "repeat_one", h.View())
}

func TestRepeatErrorKeepsState(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Emit(models.PlayerEvent{Type: models.EventTypePlaying, Playing: &models.PlayingEventData{}})
	h.daemon.SetStatus("/player/repeat_context", 500)
	h.Key("r")
	if v := h.View(); strings.Contains(v, "⟳") {
		t.Fatalf("indicator after failed repeat:\n%s", v)
	}
}
