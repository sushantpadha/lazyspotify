package app

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

// No rendered line may exceed the terminal width, whatever the title holds.
func TestWideCharTitlesNeverOverflow(t *testing.T) {
	const w = 80
	h := newHarness(t, w, 24)
	long := "🎵 日本語のとても長いタイトル 👨‍👩‍👧 café " + strings.Repeat("日本🎵", 20)
	h.Emit(models.PlayerEvent{Type: models.EventTypeMetadata, Metadata: &models.MetadataEventData{
		URI: "spotify:track:wide", Name: long, ContextURI: "spotify:album:x",
		ArtistNames: []string{"👨‍👩‍👧 アーティスト"}, AlbumName: long, Duration: 200000,
	}})
	check := func(label string) {
		t.Helper()
		for i, line := range strings.Split(h.View(), "\n") {
			if lw := ansi.StringWidth(line); lw > w {
				t.Errorf("%s: line %d is %d cells > %d: %q", label, i, lw, w, line)
			}
		}
	}
	check("player")
	h.openRecent()
	check("recent list")
}
