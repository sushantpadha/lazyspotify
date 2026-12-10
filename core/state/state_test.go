package state

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

type sample struct {
	Name  string
	Count int
}

func setup(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "state")
	t.Setenv("LAZYSPOTIFY_STATE_DIR", dir)
	return dir
}

func TestRoundTrip(t *testing.T) {
	setup(t)
	want := sample{Name: "x", Count: 3}
	if err := Save("roundtrip.json", want); err != nil {
		t.Fatal(err)
	}
	got, err := Load[sample]("roundtrip.json")
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestNestedName(t *testing.T) {
	dir := setup(t)
	if err := Save("cache/x.json", 7); err != nil {
		t.Fatal(err)
	}
	if got, err := Load[int]("cache/x.json"); err != nil || got != 7 {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "cache", "x.json")); err != nil {
		t.Fatal(err)
	}
}

func TestMissingFile(t *testing.T) {
	setup(t)
	got, err := Load[sample]("missing.json")
	if err != nil {
		t.Fatal(err)
	}
	if got != (sample{}) {
		t.Fatalf("want zero value, got %+v", got)
	}
}

func TestCorruptFileQuarantined(t *testing.T) {
	for name, body := range map[string]string{
		"badjson": "{not json",
	} {
		t.Run(name, func(t *testing.T) {
			dir := setup(t)
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "s.json"), []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := Load[sample]("s.json")
			if err != nil {
				t.Fatal(err)
			}
			if got != (sample{}) {
				t.Fatalf("want zero value, got %+v", got)
			}
			if _, err := os.Stat(filepath.Join(dir, "s.json")); !os.IsNotExist(err) {
				t.Fatalf("corrupt file still in place: %v", err)
			}
			matches, _ := filepath.Glob(filepath.Join(dir, "s.json.corrupt-*"))
			if len(matches) != 1 {
				t.Fatalf("want one quarantined file, got %v", matches)
			}
		})
	}
}

func TestUnknownVersionLeftAlone(t *testing.T) {
	dir := setup(t)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	body := []byte(`{"version":99,"data":{"Name":"x"}}`)
	p := filepath.Join(dir, "s.json")
	if err := os.WriteFile(p, body, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Load[sample]("s.json")
	if err == nil {
		t.Fatal("Load succeeded on unknown envelope version")
	}
	if got != (sample{}) {
		t.Fatalf("want zero value, got %+v", got)
	}
	if b, err := os.ReadFile(p); err != nil || string(b) != string(body) {
		t.Fatalf("file changed: %q, %v", b, err)
	}
	if matches, _ := filepath.Glob(p + ".corrupt-*"); len(matches) != 0 {
		t.Fatalf("unexpected quarantine: %v", matches)
	}
}

func TestLockKeyIsCleaned(t *testing.T) {
	for _, name := range []string{"lockkey/x.json", "./lockkey/x.json", "lockkey//x.json"} {
		lock(name)()
	}
	n := 0
	locks.Range(func(k, _ any) bool {
		if strings.Contains(k.(string), "lockkey") {
			n++
		}
		return true
	})
	if n != 1 {
		t.Fatalf("want one lock for all spellings, got %d", n)
	}
}

func TestConcurrentSaves(t *testing.T) {
	setup(t)
	const n = 50
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := Save("race.json", sample{Name: strings.Repeat("v", i*100), Count: i}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	got, err := Load[sample]("race.json")
	if err != nil {
		t.Fatal(err)
	}
	if got.Count < 0 || got.Count >= n || got.Name != strings.Repeat("v", got.Count*100) {
		t.Fatalf("torn or unknown value: count=%d len(name)=%d", got.Count, len(got.Name))
	}
}

func TestRejectsBadNames(t *testing.T) {
	setup(t)
	for _, name := range []string{"..", "../x.json", "a/../../x.json", "/abs.json", ""} {
		if err := Save(name, 1); err == nil {
			t.Errorf("Save(%q) succeeded", name)
		}
		if _, err := Load[int](name); err == nil {
			t.Errorf("Load(%q) succeeded", name)
		}
	}
}

func TestFileMode(t *testing.T) {
	dir := setup(t)
	if err := Save("mode.json", 1); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, "mode.json"))
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("mode %v, want 0600", perm)
	}
	dinfo, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if perm := dinfo.Mode().Perm(); perm != 0o700 {
		t.Fatalf("dir mode %v, want 0700", perm)
	}
}

func TestDirEnvOverride(t *testing.T) {
	dir := setup(t)
	got, err := Dir()
	if err != nil || got != dir {
		t.Fatalf("Dir() = %q, %v; want %q", got, err, dir)
	}
	t.Setenv("LAZYSPOTIFY_STATE_DIR", "")
	t.Setenv("XDG_STATE_HOME", "/tmp/xdg")
	want := "/tmp/xdg/lazyspotify"
	if runtime.GOOS == "darwin" {
		return
	}
	if got, _ := Dir(); got != want {
		t.Fatalf("Dir() = %q, want %q", got, want)
	}
}
