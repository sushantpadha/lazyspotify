// Package state is the single place on-disk app state is read and written.
// Each file is JSON in a versioned envelope, replaced atomically with mode 0600.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/logger"
)

const (
	// version is the envelope format version only. It changes when the
	// envelope itself changes, never for a feature's data shape: callers that
	// evolve their schema version it inside their own data.
	version   = 1
	filePerm  = 0o600
	dirPerm   = 0o700
	tmpPrefix = ".state-"
	tmpSuffix = ".tmp"
	// staleTempAge keeps a concurrent writer's temp file safe from the sweep.
	staleTempAge = time.Hour
)

type envelope struct {
	Version int             `json:"version"`
	Data    json.RawMessage `json:"data"`
}

// locks serializes Load and Save per cleaned name (*sync.Mutex values).
var locks sync.Map

// sweptDirs records directories already swept for stale temp files.
var sweptDirs sync.Map

func lock(name string) func() {
	m, _ := locks.LoadOrStore(filepath.Clean(name), &sync.Mutex{})
	mu := m.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

// Dir returns the state directory: $LAZYSPOTIFY_STATE_DIR, else
// ~/Library/Application Support/lazyspotify/state on macOS, else
// $XDG_STATE_HOME/lazyspotify, else ~/.local/state/lazyspotify.
// It is created 0700 on first Save.
func Dir() (string, error) {
	if dir := os.Getenv("LAZYSPOTIFY_STATE_DIR"); dir != "" {
		return dir, nil
	}
	if runtime.GOOS == "darwin" {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("resolve state directory: %w", err)
		}
		return filepath.Join(base, "lazyspotify", "state"), nil
	}
	if xdg := os.Getenv("XDG_STATE_HOME"); xdg != "" {
		return filepath.Join(xdg, "lazyspotify"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve state directory: %w", err)
	}
	return filepath.Join(home, ".local", "state", "lazyspotify"), nil
}

// path resolves name inside Dir. Nested names like "cache/x" are fine;
// absolute paths and anything escaping the dir are rejected.
func path(name string) (string, error) {
	if !filepath.IsLocal(name) {
		return "", fmt.Errorf("invalid state name %q", name)
	}
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

// Load reads name. A missing file yields the zero value. A corrupt file (bad
// JSON) is moved to <name>.corrupt-<unix ts> and also yields the zero value.
// An unknown envelope version means a newer app wrote the file: it is left
// alone and Load returns the zero value with an error. I/O failures also
// return an error.
func Load[T any](name string) (T, error) {
	var zero T
	p, err := path(name)
	if err != nil {
		return zero, err
	}
	defer lock(name)()

	raw, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return zero, nil
	}
	if err != nil {
		return zero, fmt.Errorf("read state %s: %w", p, err)
	}

	var env envelope
	var v T
	err = json.Unmarshal(raw, &env)
	if err == nil && env.Version != version {
		return zero, fmt.Errorf("state %s has envelope version %d, this build reads %d; left untouched", p, env.Version, version)
	}
	if err == nil {
		err = json.Unmarshal(env.Data, &v)
	}
	if err == nil {
		return v, nil
	}

	quarantined, qerr := quarantine(p)
	if qerr != nil {
		return zero, fmt.Errorf("parse state %s: %w; quarantine failed: %v", p, err, qerr)
	}
	logger.Log.Warn().Err(err).Str("path", p).Str("quarantined_path", quarantined).
		Msg("state file was unreadable; moved it aside and starting fresh")
	return zero, nil
}

// Save writes v to name via temp file, fsync and rename, so readers never see
// a torn file.
func Save[T any](name string, v T) error {
	p, err := path(name)
	if err != nil {
		return err
	}
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode state %s: %w", name, err)
	}
	data, err = json.Marshal(envelope{Version: version, Data: data})
	if err != nil {
		return fmt.Errorf("encode state %s: %w", name, err)
	}

	defer lock(name)()

	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("create state directory %s: %w", dir, err)
	}
	if _, swept := sweptDirs.LoadOrStore(dir, struct{}{}); !swept {
		sweepStaleTemps(dir)
	}

	tmp, err := os.CreateTemp(dir, tmpPrefix+"*"+tmpSuffix)
	if err != nil {
		return fmt.Errorf("create temporary state file in %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if err := tmp.Chmod(filePerm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("set permissions on %s: %w", tmpName, err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write state %s: %w", tmpName, err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync state %s: %w", tmpName, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close state %s: %w", tmpName, err)
	}
	if err := os.Rename(tmpName, p); err != nil {
		return fmt.Errorf("replace state %s: %w", p, err)
	}
	syncDir(dir)
	return nil
}

// quarantine moves an unreadable file aside, keeping it as evidence.
func quarantine(p string) (string, error) {
	base := fmt.Sprintf("%s.corrupt-%d", p, time.Now().UTC().Unix())
	for attempt := range 10 {
		target := base
		if attempt > 0 {
			target = fmt.Sprintf("%s-%d", base, attempt)
		}
		if _, err := os.Stat(target); err == nil {
			continue
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		if err := os.Rename(p, target); err != nil {
			return "", err
		}
		return target, nil
	}
	return "", fmt.Errorf("no free quarantine path for %s", p)
}

// sweepStaleTemps removes temp files left by a crash between create and rename.
func sweepStaleTemps(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-staleTempAge)
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasPrefix(n, tmpPrefix) || !strings.HasSuffix(n, tmpSuffix) {
			continue
		}
		if info, err := e.Info(); err == nil && info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, n))
		}
	}
}

// syncDir flushes the directory entry after a rename. Best effort.
func syncDir(dir string) {
	if h, err := os.Open(dir); err == nil {
		_ = h.Sync()
		_ = h.Close()
	}
}
