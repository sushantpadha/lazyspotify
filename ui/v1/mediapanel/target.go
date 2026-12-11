package mediapanel

import (
	"strings"

	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
)

// SearchFocused reports whether the search input has keyboard focus.
func (m *Model) SearchFocused() bool {
	return m.searchFocused
}

// Selection is the selected row of the focused list and what kind of thing
// it is: Tracks, Albums, Playlists or Artists. Entity.ID is that thing's URI.
// Recent rows resolve to what they play: a track in the tracks view, the
// album or playlist in the contexts view.
func (m *Model) Selection() (common.Entity, common.ListKind, bool) {
	entity, ok := m.selectedEntity()
	if !ok {
		return common.Entity{}, 0, false
	}
	list := m.activePanel().activeList()
	if list.Kind() != common.Recent {
		return entity, list.Kind(), true
	}
	if list.Request().Kind != common.GetRecentContexts {
		return entity, common.Tracks, true
	}
	entity.ID = entity.ContextURI
	if strings.HasPrefix(entity.ContextURI, "spotify:album:") {
		return entity, common.Albums, true
	}
	return entity, common.Playlists, true
}
