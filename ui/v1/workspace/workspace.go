// Package workspace is the panel state machine (closed, side, full) and the
// view state that survives a restart: that state and the pinned playlist.
package workspace

import "github.com/dubeyKartikay/lazyspotify/core/state"

// Mode is how much of the screen the browser takes.
type Mode int

const (
	Closed Mode = iota // cassette only
	Side               // browser beside the cassette
	Full               // two columns and a now-playing bar, no cassette
)

// Next is the mode P switches to: closed, side, full, closed.
func (m Mode) Next() Mode { return (m + 1) % 3 }

const (
	fileName    = "workspace.json"
	dataVersion = 1
)

// Saved is what is written to workspace.json.
type Saved struct {
	Version int    `json:"version"`
	Mode    Mode   `json:"mode"`
	PinURI  string `json:"pin_uri,omitempty"`
	PinName string `json:"pin_name,omitempty"`
}

// Load reads the saved state; a missing or bad file gives the zero value.
func Load() Saved {
	s, _ := state.Load[Saved](fileName)
	if s.Mode < Closed || s.Mode > Full {
		s.Mode = Closed
	}
	return s
}

func Save(s Saved) error {
	s.Version = dataVersion
	return state.Save(fileName, s)
}
