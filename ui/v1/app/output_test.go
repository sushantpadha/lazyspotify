package app

import (
	"strings"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/core/output"
)

func stubOutputs(h *harness, devs ...string) {
	for _, f := range h.m.features {
		if o, ok := f.(*outputFeature); ok {
			o.list = func() ([]string, error) { return devs, nil }
		}
	}
}

func TestOutputPickerSelectPersistsAndRestartReapplies(t *testing.T) {
	dir := t.TempDir()
	h := newHarnessIn(t, dir, 100, 30)
	stubOutputs(h, "sink.a", "sink.b")

	h.Key("o")
	if !h.m.overlayOpen(outputOverlayID) {
		t.Fatal("picker not open")
	}
	assertGolden(t, "output_picker", h.View())

	h.Key("down")
	h.Key("enter")
	if h.m.overlay != nil {
		t.Fatal("picker still open")
	}
	if got := h.daemon.Output(); got != "sink.a" {
		t.Fatalf("daemon output %q", got)
	}
	if v := h.View(); !strings.Contains(v, "Output: sink.a") {
		t.Fatalf("no notice:\n%s", v)
	}
	if d, _ := output.Load(); d != "sink.a" {
		t.Fatalf("saved %q", d)
	}

	// the current device carries the mark next time
	h.Key("o")
	if v := h.View(); !strings.Contains(v, "● sink.a") {
		t.Fatalf("no current mark:\n%s", v)
	}

	h2 := newHarnessWith(t, dir, 100, 30, func(h *harness) { stubOutputs(h, "sink.a", "sink.b") })
	if got := h2.daemon.Output(); got != "sink.a" {
		t.Fatalf("not re-applied on restart: %q", got)
	}
}

func TestOutputSelectDefaultSendsEmpty(t *testing.T) {
	h := newHarness(t, 100, 30)
	stubOutputs(h, "sink.a")
	h.Key("o")
	h.Key("enter")
	reqs := h.daemon.Requests()
	if len(reqs) == 0 || reqs[len(reqs)-1].Path != "/player/output" {
		t.Fatalf("requests %+v", reqs)
	}
	if d, _ := output.Load(); d != "" || h.daemon.Output() != "" {
		t.Fatal("default not selected")
	}
}

func TestOutputFailedSwitchRestoresPreviousAndDoesNotSave(t *testing.T) {
	h := newHarness(t, 100, 30)
	stubOutputs(h, "sink.a", "sink.b")
	h.Key("o")
	h.Key("down")
	h.Key("enter") // sink.a works
	h.Key("o")
	h.Key("down")
	h.Key("down")
	h.daemon.Reset()
	h.daemon.SetStatus("/player/output", 500)
	h.Key("enter") // sink.b fails
	reqs := queueReqs(h, "/player/output")
	if len(reqs) != 2 || reqs[0].Body["device"] != "sink.b" || reqs[1].Body["device"] != "sink.a" {
		t.Fatalf("output requests = %+v, want sink.b then back to sink.a", reqs)
	}
	if d, _ := output.Load(); d != "sink.a" {
		t.Fatalf("saved %q, want sink.a", d)
	}
	if v := h.View(); !strings.Contains(v, "Failed to set output") {
		t.Fatalf("no failure notice:\n%s", v)
	}
}

func TestOutputSavedDeviceGoneIsClearedOnReady(t *testing.T) {
	dir := t.TempDir()
	h := newHarnessIn(t, dir, 100, 30)
	stubOutputs(h, "sink.a")
	h.Key("o")
	h.Key("down")
	h.Key("enter")
	if d, _ := output.Load(); d != "sink.a" {
		t.Fatalf("saved %q", d)
	}

	h2 := newHarnessWith(t, dir, 100, 30, func(h *harness) { stubOutputs(h, "sink.b") })
	for _, r := range h2.startup {
		if r.Path == "/player/output" {
			t.Fatalf("re-applied an unlisted device: %+v", r)
		}
	}
	if d, _ := output.Load(); d != "" {
		t.Fatalf("saved device %q not cleared", d)
	}
}

func TestOutputListResultDroppedOverAnotherOverlay(t *testing.T) {
	h := newHarness(t, 100, 30)
	h.Key("Q")
	if !h.m.overlayOpen(queueOverlayID) {
		t.Fatal("queue overlay not open")
	}
	h.Send(outputListedMsg{devices: []string{"sink.a"}})
	if !h.m.overlayOpen(queueOverlayID) {
		t.Fatal("output picker replaced the queue overlay")
	}
}
