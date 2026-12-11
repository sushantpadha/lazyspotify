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

	h2 := newHarnessIn(t, dir, 100, 30)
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
