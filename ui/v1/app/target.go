package app

import "github.com/dubeyKartikay/lazyspotify/ui/v1/common"

// target is the item a lane C key (a, L, +) acts on.
type target struct {
	// Entity.ID is the item's URI and Entity.Name its title. For a Recent
	// row, Name is the "Title — Artist" label shown in the list.
	Entity common.Entity
	// Kind is Tracks, Albums, Playlists or Artists.
	Kind common.ListKind
	// FromRow is true for the selected row of the open media panel, false
	// for the playing track.
	FromRow bool
}

func (t target) IsTrack() bool { return t.Kind == common.Tracks }

// target returns what a key should act on: the selected row of the focused
// list while the media panel is open, else the playing track. ok is false when
// there is no such item (empty list, nothing playing).
func (m *Model) target() (target, bool) {
	if m.mediaCenter.IsOpen() {
		entity, kind, ok := m.mediaCenter.Selection()
		return target{Entity: entity, Kind: kind, FromRow: true}, ok
	}
	if m.songInfo.URI == "" {
		return target{}, false
	}
	return target{Entity: common.Entity{ID: m.songInfo.URI, Name: m.songInfo.Title, Desc: m.songInfo.Artist}, Kind: common.Tracks}, true
}

// textInputFocused reports whether a text input (search, list filter, overlay
// filter) owns the keyboard, in which
// case single-letter feature keys must not fire.
func (m *Model) textInputFocused() bool {
	return m.mediaCenter.SearchFocused() || m.mediaCenter.TypingActive() || (m.overlay != nil && m.overlay.HasFilter())
}
