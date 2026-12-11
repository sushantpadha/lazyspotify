package settings

import (
	"os"
	"path/filepath"

	"github.com/dubeyKartikay/lazyspotify/core/state"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

// legacy maps the old on/off state files to the config key that replaced them.
var legacy = []struct{ file, key string }{
	{"lyrics.json", "lyrics.enabled"},
	{"visualizer.json", "visualizer.enabled"},
}

type legacyState struct {
	Off *bool `json:"off"`
}

// MigrateLegacy moves the old lyrics.json / visualizer.json choices into
// config.yml, once: the state file is removed afterwards. A key missing from
// config.yml takes the saved choice. A key present stays, except that a saved
// "off" still turns an "on" off, as it did before the move.
func MigrateLegacy() error {
	dir, err := state.Dir()
	if err != nil {
		return err
	}
	var firstErr error
	for _, l := range legacy {
		st, err := state.Load[legacyState](l.file)
		if err != nil || st.Off == nil {
			continue
		}
		s, _ := Find(l.key)
		root, _, perr := parseFile(utils.ConfigPath())
		switch {
		case perr != nil:
			continue // unreadable config: try again next start
		case !root.has(l.key):
			err = Set(l.key, !*st.Off)
		case *st.Off && s.Get(utils.GetConfig()) == true:
			err = Set(l.key, false)
		}
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		_ = os.Remove(filepath.Join(dir, l.file))
	}
	return firstErr
}
