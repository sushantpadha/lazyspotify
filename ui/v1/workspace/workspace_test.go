package workspace

import "testing"

func TestModeCycles(t *testing.T) {
	m := Closed
	for _, want := range []Mode{Side, Full, Closed} {
		if m = m.Next(); m != want {
			t.Fatalf("got %v want %v", m, want)
		}
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
	if got := Load(); got.Mode != Closed || got.PinURI != "" {
		t.Fatalf("empty load = %+v", got)
	}
	if err := Save(Saved{Mode: Full, PinURI: "spotify:playlist:x", PinName: "X"}); err != nil {
		t.Fatal(err)
	}
	got := Load()
	if got.Mode != Full || got.PinURI != "spotify:playlist:x" || got.PinName != "X" {
		t.Fatalf("load = %+v", got)
	}
}
