package medialist

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
)

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return cmd
}

func (m *Model) StartLoading() tea.Cmd {
	m.state = Loading
	return tea.Batch(m.list.StartSpinner())
}

func (m *Model) StopLoading() {
	m.state = Ready
	m.list.StopSpinner()
}

func (m *Model) SetContent(entities []common.Entity, kind common.ListKind) tea.Cmd {
	m.kind = kind
	m.items = entities
	m.StopLoading()
	if m.filter.on {
		if !m.filter.full && !m.filter.loading {
			m.filter.src = entities
		}
		return m.applyFilter(true)
	}
	setItemsCmd := m.setEntities(entities)
	logger.Log.Info().Any("items", entities).Int("kind", int(kind)).Msg("set content")
	return setItemsCmd
}

func (m *Model) setEntities(entities []common.Entity) tea.Cmd {
	bubbleItems := make([]list.Item, 0, len(entities))
	for _, entity := range entities {
		if entity.Name != "" {
			bubbleItems = append(bubbleItems, listItem{entity: entity, wide: m.wide})
		}
	}
	return m.list.SetItems(bubbleItems)
}

func (m *Model) ApplyPagination(info common.PaginationInfo, request common.MediaRequest) {
	if request.Page <= 0 {
		request.Page = 1
	}
	m.request.Kind = request.Kind
	m.request.PanelKind = request.PanelKind
	m.kind = common.KindForRequestKind(request.Kind)
	m.request.EntityURI = request.EntityURI
	m.request.ContextURI = request.ContextURI
	m.request.ContextName = request.ContextName
	m.request.Query = request.Query
	m.request.ShowLoading = true

	m.pagination.CurrentPage = request.Page
	m.pagination.TotalItems = info.TotalItems
	m.pagination.TotalPages = info.TotalPages
	m.pagination.HasNext = info.HasNext
	m.pagination.HasPrev = request.Page > 1
	m.pagination.NextCursor = info.NextCursor

	if len(m.pagination.history) < request.Page {
		missing := request.Page - len(m.pagination.history)
		for i := 0; i < missing; i++ {
			m.pagination.history = append(m.pagination.history, "")
		}
	} else {
		m.pagination.history = m.pagination.history[:request.Page]
	}
	m.pagination.history[request.Page-1] = request.Cursor

	m.pagination.PrevCursor = ""
	if request.Page > 1 {
		m.pagination.PrevCursor = m.pagination.history[request.Page-2]
	}

	totalPages := m.pagination.TotalPages
	if totalPages <= 0 {
		totalPages = 1
	}
	m.pager.TotalPages = totalPages
	m.pager.Page = max(0, m.pagination.CurrentPage-1)
	m.list.Title = common.ListTitle(m.kind)
}

// PageRequest is the request that reloads the page on screen. False before the
// first load, while loading and while a filter is active.
func (m *Model) PageRequest() (common.MediaRequest, bool) {
	page := m.pagination.CurrentPage
	if m.state != Ready || m.filter.on || page < 1 || page > len(m.pagination.history) {
		return common.MediaRequest{}, false
	}
	r := m.request
	r.Page = page
	r.Cursor = m.pagination.history[page-1]
	r.Refresh = true
	return r, true
}

func (m *Model) NextPageRequest() (common.MediaRequest, bool) {
	if !m.pagination.HasNext || m.pagination.NextCursor == "" {
		return common.MediaRequest{}, false
	}
	return common.MediaRequest{
		Kind:        m.request.Kind,
		PanelKind:   m.request.PanelKind,
		Cursor:      m.pagination.NextCursor,
		Page:        m.pagination.CurrentPage + 1,
		EntityURI:   m.request.EntityURI,
		ContextURI:  m.request.ContextURI,
		ContextName: m.request.ContextName,
		Query:       m.request.Query,
		ShowLoading: true,
	}, true
}

func (m *Model) PrevPageRequest() (common.MediaRequest, bool) {
	if !m.pagination.HasPrev {
		return common.MediaRequest{}, false
	}
	return common.MediaRequest{
		Kind:        m.request.Kind,
		PanelKind:   m.request.PanelKind,
		Cursor:      m.pagination.PrevCursor,
		Page:        m.pagination.CurrentPage - 1,
		EntityURI:   m.request.EntityURI,
		ContextURI:  m.request.ContextURI,
		ContextName: m.request.ContextName,
		Query:       m.request.Query,
		ShowLoading: true,
	}, true
}

func (m *Model) SetStatus(message string) tea.Cmd {
	return m.list.NewStatusMessage(message)
}

type listItem struct {
	entity common.Entity
	wide   bool // full screen: add duration and date added to the description
}

func (i listItem) Title() string {
	return i.entity.Name
}

func (i listItem) Description() string {
	if !i.wide {
		return i.entity.Desc
	}
	parts := []string{}
	if i.entity.Desc != "" {
		parts = append(parts, i.entity.Desc)
	}
	if d := i.entity.DurationMs; d > 0 {
		parts = append(parts, fmt.Sprintf("%d:%02d", d/60000, d/1000%60))
	}
	if i.entity.Added != "" {
		parts = append(parts, "added "+i.entity.Added)
	}
	return strings.Join(parts, " • ")
}

// SetWide switches the rows between the side-panel and the full-screen
// description. It is cheap when nothing changes.
func (m *Model) SetWide(on bool) {
	if m.wide == on {
		return
	}
	m.wide = on
	items := m.list.Items()
	for i, it := range items {
		if li, ok := it.(listItem); ok {
			li.wide = on
			items[i] = li
		}
	}
	m.list.SetItems(items)
}

func (i listItem) FilterValue() string {
	return fmt.Sprintf("%s %s", i.entity.Name, i.entity.Desc)
}

// Index is the selected item's position in the whole list.
func (m *Model) Index() int {
	return m.list.Index()
}

// Reselect selects the first item matching match, else the item at fallback
// (clamped). It keeps a selection stable across a content refresh and reports
// whether match found an item.
func (m *Model) Reselect(match func(common.Entity) bool, fallback int) bool {
	items := m.list.Items()
	for i, it := range items {
		if li, ok := it.(listItem); ok && match(li.entity) {
			m.list.Select(i)
			return true
		}
	}
	if len(items) > 0 {
		m.list.Select(min(max(fallback, 0), len(items)-1))
	}
	return false
}
