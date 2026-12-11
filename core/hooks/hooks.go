// Package hooks runs the user's track-change command and keeps now-playing.json.
// Not safe for concurrent use: drive it from the Bubble Tea update loop.
package hooks

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

var timeout = 2 * time.Second

// Runner reacts to player events.
type Runner struct {
	argv    []string
	lastURI string
	cur     *models.MetadataEventData
	playing bool
	wg      sync.WaitGroup
}

// New returns a Runner; an empty argv disables the hook (now-playing.json still written).
func New(argv []string) *Runner { return &Runner{argv: argv} }

// Wait blocks until running hooks finish (tests).
func (r *Runner) Wait() { r.wg.Wait() }

// OnEvent handles metadata, playing, paused and stopped events.
func (r *Runner) OnEvent(ev models.PlayerEvent) {
	switch ev.Type {
	case models.EventTypeMetadata:
		m := ev.Metadata
		if m == nil {
			return
		}
		r.cur = m
		r.writeNowPlaying()
		if m.URI == r.lastURI || len(r.argv) == 0 {
			r.lastURI = m.URI
			return
		}
		r.lastURI = m.URI
		artist := strings.Join(m.ArtistNames, ", ")
		repl := strings.NewReplacer("{title}", m.Name, "{artist}", artist, "{album}", m.AlbumName, "{uri}", m.URI)
		argv := make([]string, len(r.argv))
		for i, a := range r.argv {
			argv[i] = repl.Replace(a)
		}
		env := []string{"LS_TITLE=" + m.Name, "LS_ARTIST=" + artist, "LS_ALBUM=" + m.AlbumName, "LS_URI=" + m.URI}
		r.wg.Add(1)
		go func() {
			defer r.wg.Done()
			if err := run(argv, env); err != nil {
				logger.Log.Warn().Err(err).Msg("track-change hook failed")
			}
		}()
	case models.EventTypePlaying:
		r.playing = true
		r.writeNowPlaying()
	case models.EventTypePaused, models.EventTypeStopped:
		r.playing = false
		r.writeNowPlaying()
	}
}

// run executes argv directly (no shell) and kills its process group on timeout.
func run(argv, env []string) error {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = append(os.Environ(), env...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(timeout):
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done
		return fmt.Errorf("hook timed out after %s", timeout)
	}
}

func (r *Runner) writeNowPlaying() {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" || r.cur == nil {
		return
	}
	dir = filepath.Join(dir, "lazyspotify")
	b, _ := json.Marshal(map[string]any{
		"title": r.cur.Name, "artist": strings.Join(r.cur.ArtistNames, ", "), "album": r.cur.AlbumName,
		"uri": r.cur.URI, "duration_ms": r.cur.Duration, "playing": r.playing,
	})
	err := os.MkdirAll(dir, 0o700)
	if err == nil {
		tmp := filepath.Join(dir, "now-playing.json.tmp")
		if err = os.WriteFile(tmp, b, 0o600); err == nil {
			err = os.Rename(tmp, filepath.Join(dir, "now-playing.json"))
		}
	}
	if err != nil {
		logger.Log.Warn().Err(err).Msg("writing now-playing.json failed")
	}
}
