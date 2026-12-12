package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCacheClearRemovesCacheDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LAZYSPOTIFY_STATE_DIR", dir)
	f := filepath.Join(dir, "cache", "playlists-1")
	if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	cacheHandler([]string{"cache", "clear"})
	if _, err := os.Stat(filepath.Dir(f)); err == nil {
		t.Fatal("cache dir still there")
	}
}
