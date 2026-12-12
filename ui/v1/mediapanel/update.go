package mediapanel

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/medialist"
)

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if m.searchFocused {
			return m.updateSearchInput(msg)
		}
		if m.activePanel().activeList().FilterFocused() {
			return m.updateFilterInput(msg)
		}
		if key.Matches(msg, m.keys.MoreInfo) {
			return m.toggleInfo()
		}
		if m.infoOpen {
			switch {
			case key.Matches(msg, m.keys.Cancel):
				m.closeInfo()
				return nil
			case key.Matches(msg, m.keys.Back):
				m.closeInfo()
				return nil
			case key.Matches(msg, m.keys.InfoScrollUp):
				m.syncInfoViewportLayout()
				m.infoViewport.PageUp()
				return nil
			case key.Matches(msg, m.keys.InfoScrollDown):
				m.syncInfoViewportLayout()
				m.infoViewport.PageDown()
				return nil
			}
		}
		if key.Matches(msg, m.keys.Filter) {
			return m.startFilter()
		}
		if key.Matches(msg, m.keys.Cancel) && m.activePanel().activeList().FilterActive() {
			return m.clearFilter()
		}
		if key.Matches(msg, m.keys.Search) {
			return m.focusSearch()
		}
		if key.Matches(msg, m.keys.Back) && m.activePanel().depth() == 1 {
			if m.searchQuery != "" {
				return m.clearSearchAndReload()
			}
			return m.activePanel().SetStatus("Library")
		}
		if key.Matches(msg, m.keys.CycleLibrary) {
			return m.activateNextPanel()
		}
		if key.Matches(msg, m.keys.Recent) && m.activePanel().kind == common.Recent {
			return m.activePanel().toggleRecentView()
		}
	}
	beforeSelection := ""
	if entity, ok := m.selectedEntity(); ok {
		beforeSelection = m.selectionSignature(entity)
	}
	cmd := m.activePanel().Update(msg, m.keys)
	if m.infoOpen {
		afterSelection := ""
		if entity, ok := m.selectedEntity(); ok {
			afterSelection = m.selectionSignature(entity)
		}
		if beforeSelection != afterSelection {
			m.refreshInfoForSelection(true)
		}
	}
	return cmd
}

func (m *Model) StartLoading(kind common.ListKind) tea.Cmd {
	return m.panelForKind(kind).activeList().StartLoading()
}

func (m *Model) SetStatus(kind common.ListKind, message string) tea.Cmd {
	return m.panelForKind(kind).SetStatus(message)
}

func (m *Model) SetContent(entities []common.Entity, kind common.ListKind, pagination common.PaginationInfo, request common.MediaRequest) tea.Cmd {
	cmd := m.panelForKind(request.PanelKind).SetContent(entities, kind, pagination, request)
	if request.PanelKind == m.activePanel().kind {
		m.syncInfoContent(request.PanelKind != common.Recent) // Recent refreshes live: keep the info scroll
	}
	return cmd
}

// RefreshRecent reloads the Recent panel's current view once it has been shown.
func (m *Model) RefreshRecent() tea.Cmd {
	p := m.panelForKind(common.Recent)
	if p.activeList().State() == medialist.Initialized {
		return nil
	}
	return p.recentRequest(p.activeList().Request().Kind)
}

func (m *Model) activateNextPanel() tea.Cmd {
	m.active = (m.active + 1) % len(m.panels)
	m.syncInfoContent(true)
	return m.activePanel().Prepare(m.searchQuery)
}

func (m *Model) updateSearchInput(msg tea.KeyPressMsg) tea.Cmd {
	if key.Matches(msg, m.keys.Cancel) {
		m.blurSearch()
		return nil
	}
	if key.Matches(msg, m.keys.Select) {
		return m.submitSearch()
	}
	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	return cmd
}

// filterOwner is the list in the stack whose current filter run made req.
func (p *panel) filterOwner(req common.MediaRequest) *medialist.Model {
	for i := range p.lists.Items {
		if p.lists.Items[i].OwnsFilterRequest(req) {
			return &p.lists.Items[i]
		}
	}
	return nil
}

// FilterLoadFailed ends the full-load run that req belongs to.
func (m *Model) FilterLoadFailed(req common.MediaRequest) {
	if l := m.panelForKind(req.PanelKind).filterOwner(req); l != nil {
		l.FilterLoadFailed(req)
	}
}

// RefreshRequest is the page the visible list shows, as a request that reloads
// it in place. False while nothing is shown or a filter is active.
func (m *Model) RefreshRequest() (common.MediaRequest, bool) {
	return m.activePanel().activeList().PageRequest()
}

func (p *panel) activeList() *medialist.Model {
	return p.lists.Peek()
}

func (p *panel) Update(msg tea.Msg, keys common.AppKeyMap) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case (key.Matches(msg, keys.NextPage) || key.Matches(msg, keys.PrevPage)) && p.activeList().FilterActive():
			// paging would change the pager but not the filtered rows
			return p.activeList().SetStatus("Clear the filter to change page")
		case key.Matches(msg, keys.Select):
			cmds := []tea.Cmd{}
			if req, ok := p.selectedAction(); ok {
				cmds = append(cmds, func() tea.Msg { return req })
			}
			return tea.Batch(cmds...)
		case key.Matches(msg, keys.NextPage):
			cmds := []tea.Cmd{}
			if req, ok := p.activeList().NextPageRequest(); ok {
				cmds = append(cmds, func() tea.Msg { return req })
			} else {
				cmds = append(cmds, p.activeList().SetStatus("No next page"))
			}
			return tea.Batch(cmds...)
		case key.Matches(msg, keys.PrevPage):
			cmds := []tea.Cmd{}
			if req, ok := p.activeList().PrevPageRequest(); ok {
				cmds = append(cmds, func() tea.Msg { return req })
			} else {
				cmds = append(cmds, p.activeList().SetStatus("No previous page"))
			}
			return tea.Batch(cmds...)
		case key.Matches(msg, keys.Back):
			cmds := []tea.Cmd{}
			if p.lists.Len() > 1 {
				p.lists.Pop()
				cmds = append(cmds, p.activeList().SetStatus("Back"))
			}
			return tea.Batch(cmds...)
		}
	}
	return p.activeList().Update(msg)
}

func (p *panel) Prepare(query string) tea.Cmd {
	if p.kind == common.Recent { // local and cheap: always refresh the relative times
		return p.recentRequest(p.activeList().Request().Kind)
	}
	if p.depth() == 1 && p.activeList().State() == medialist.Initialized {
		request := common.RootMediaRequestForListKind(p.kind, query)
		return func() tea.Msg { return request }
	}
	return nil
}

// recentRequest asks for one Recent view; it is local, so no spinner.
func (p *panel) recentRequest(kind common.MediaRequestKind) tea.Cmd {
	req := common.MediaRequest{Kind: kind, PanelKind: common.Recent, Page: 1}
	return func() tea.Msg { return req }
}

func (p *panel) toggleRecentView() tea.Cmd {
	if p.activeList().Request().Kind == common.GetRecentContexts {
		return p.recentRequest(common.GetRecentTracks)
	}
	return p.recentRequest(common.GetRecentContexts)
}

func (p *panel) SetStatus(message string) tea.Cmd {
	return p.activeList().SetStatus(message)
}

func (p *panel) SetContent(entities []common.Entity, kind common.ListKind, pagination common.PaginationInfo, request common.MediaRequest) tea.Cmd {
	if request.Accumulate {
		// Only the list whose filter run asked for the page takes it; a stale page is dropped.
		if l := p.filterOwner(request); l != nil {
			if next, more := l.AddFilterPage(entities, pagination, request); more {
				return func() tea.Msg { return next }
			}
		}
		return nil
	}
	// A Recent refresh of the view on screen keeps the user's place in it.
	prev, hadPrev := p.activeList().SelectedEntity()
	keepPlace := hadPrev && (request.Refresh || p.kind == common.Recent && request.Kind == p.activeList().Request().Kind)
	prevIndex := p.activeList().Index()
	cmd := p.activeList().SetContent(entities, kind)
	if keepPlace {
		p.activeList().Reselect(func(e common.Entity) bool {
			if request.Kind == common.GetRecentContexts {
				return e.ContextURI == prev.ContextURI // ID is the context's last track, which moves
			}
			return e.ID == prev.ID
		}, prevIndex)
	}
	p.activeList().ApplyPagination(pagination, request)
	p.activeList().SetTitle(stackTitle(p.lists.Items))
	switch request.Kind {
	case common.GetRecentTracks:
		p.activeList().SetTitle("Recent tracks")
	case common.GetRecentContexts:
		p.activeList().SetTitle("Recent contexts")
	}
	return cmd
}

func (p *panel) selectedAction() (common.MediaRequest, bool) {
	entity, ok := p.activeList().SelectedEntity()
	if !ok {
		return common.MediaRequest{}, false
	}
	kind := p.activeList().Kind()
	p.prepareForKind(kind)
	switch kind {
	case common.Playlists:
		return common.MediaRequest{Kind: common.GetPlaylistTracks, PanelKind: p.kind, Page: 1, EntityURI: entity.ID, ContextName: entity.Name, ShowLoading: true}, true
	case common.Artists:
		return common.MediaRequest{Kind: common.GetArtistAlbums, PanelKind: p.kind, Page: 1, EntityURI: entity.ID, ShowLoading: true}, true
	case common.Albums:
		return common.MediaRequest{Kind: common.GetAlbumTracks, PanelKind: p.kind, Page: 1, EntityURI: entity.ID, ContextName: entity.Name, ShowLoading: true}, true
	case common.Tracks:
		return common.MediaRequest{
			Kind:        common.PlayTrack,
			PanelKind:   p.kind,
			EntityURI:   entity.ID,
			ContextURI:  p.activeList().Request().EntityURI,
			ContextName: p.activeList().Request().ContextName,
			ShowLoading: false,
		}, true
	case common.Recent:
		return common.MediaRequest{
			Kind:        common.PlayTrack,
			PanelKind:   p.kind,
			EntityURI:   entity.ID,
			ContextURI:  entity.ContextURI,
			ContextName: entity.ContextName,
		}, true
	default:
		return common.MediaRequest{}, false
	}
}

func (p *panel) prepareForKind(kind common.ListKind) {
	if kind == common.Tracks || kind == common.Recent {
		return
	}
	p.lists.Push(medialist.NewModel(kind))
}

func stackTitle(lists []medialist.Model) string {
	if len(lists) == 0 {
		return "Media"
	}
	if len(lists) == 1 {
		return common.ListTitle(lists[0].Kind())
	}

	parts := make([]string, 0, len(lists))
	for i := 0; i < len(lists)-1; i++ {
		parts = append(parts, common.ListTitleAbbr(lists[i].Kind()))
	}
	parts = append(parts, common.ListTitle(lists[len(lists)-1].Kind()))
	return strings.Join(parts, ">")
}
