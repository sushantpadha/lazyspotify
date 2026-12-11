package hooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

func meta(uri string) models.PlayerEvent {
	return models.PlayerEvent{Type: models.EventTypeMetadata, Metadata: &models.MetadataEventData{
		URI: uri, Name: "Song $(x)", ArtistNames: []string{"A", "B"}, AlbumName: "Alb", Duration: 1234,
	}}
}

func TestHookArgvEnvAndDedupe(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out")
	t.Setenv("HOOK_OUT", out)
	t.Setenv("XDG_RUNTIME_DIR", "")
	script, _ := filepath.Abs("testdata/hook.sh")
	r := New([]string{script, "{title}", "{artist}", "{album}", "{uri}"})
	r.OnEvent(meta("spotify:track:1"))
	r.OnEvent(meta("spotify:track:1"))
	r.Wait()
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want := "argv:Song $(x) A, B Alb spotify:track:1\nenv:Song $(x)|A, B|Alb|spotify:track:1\n"
	if string(b) != want {
		t.Fatalf("got %q want %q", b, want)
	}
	r.OnEvent(meta("spotify:track:2"))
	r.Wait()
	b, _ = os.ReadFile(out)
	if n := strings.Count(string(b), "argv:"); n != 2 {
		t.Fatalf("runs = %d, want 2", n)
	}
}

func TestTimeoutKillsHook(t *testing.T) {
	old := timeout
	timeout = 100 * time.Millisecond
	defer func() { timeout = old }()
	start := time.Now()
	err := run([]string{"sleep", "30"}, nil)
	if err == nil || time.Since(start) > 5*time.Second {
		t.Fatalf("err=%v after %v, want timeout error quickly", err, time.Since(start))
	}
}

func TestNowPlaying(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", dir)
	r := New(nil)
	read := func() map[string]any {
		b, err := os.ReadFile(filepath.Join(dir, "lazyspotify", "now-playing.json"))
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	r.OnEvent(meta("spotify:track:1"))
	m := read()
	if m["title"] != "Song $(x)" || m["artist"] != "A, B" || m["album"] != "Alb" ||
		m["uri"] != "spotify:track:1" || m["duration_ms"] != float64(1234) || m["playing"] != false {
		t.Fatalf("got %v", m)
	}
	r.OnEvent(models.PlayerEvent{Type: models.EventTypePlaying})
	if read()["playing"] != true {
		t.Fatal("want playing")
	}
	r.OnEvent(models.PlayerEvent{Type: models.EventTypePaused})
	if read()["playing"] != false {
		t.Fatal("want paused")
	}
}

func TestNoRuntimeDirNoFile(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "")
	New(nil).OnEvent(meta("spotify:track:1")) // must not panic or write
}
