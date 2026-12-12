package medialist

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/paginator"
	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/theme"
)

type State int

const (
	Initialized State = iota
	Loading
	Ready
)

type PaginationState struct {
	CurrentPage int
	TotalPages  int
	TotalItems  int
	HasNext     bool
	HasPrev     bool
	NextCursor  string
	PrevCursor  string
	history     []string
}

type Model struct {
	kind       common.ListKind
	items      []common.Entity
	list       list.Model
	pager      paginator.Model
	width      int
	height     int
	state      State
	pagination PaginationState
	request    common.MediaRequest
	filter     filterState
	fullSrc    []common.Entity // every page, once a filter has fetched them
	wide       bool            // see SetWide
}

// styleList gives l the current theme: the item delegate and the list chrome.
// It starts from a fresh list's styles so a switch back to the default theme
// leaves nothing behind.
func styleList(l *list.Model) {
	delegate := list.NewDefaultDelegate()
	delegate.Styles.NormalTitle = delegate.Styles.NormalTitle.Foreground(theme.Current().Text).PaddingLeft(1)
	delegate.Styles.NormalDesc = delegate.Styles.NormalDesc.Foreground(theme.Current().Muted).PaddingLeft(1)
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(theme.Current().Accent).Bold(true).BorderLeft(false).PaddingLeft(1)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(theme.Current().AccentDim).BorderLeft(false).PaddingLeft(1)
	delegate.SetSpacing(1)
	l.SetDelegate(delegate)

	styles := list.New(nil, delegate, 0, 0).Styles
	theme.Current().StyleList(&styles)
	styles.Title = styles.Title.MarginLeft(1)
	styles.TitleBar = lipgloss.NewStyle().MarginBottom(1)
	styles.NoItems = styles.NoItems.Foreground(theme.Current().Muted)
	l.Styles = styles
}

// Restyle re-applies the current theme after a live theme change.
func (m *Model) Restyle() {
	styleList(&m.list)
	if m.filter.on { // an open filter's input is rebuilt too, keeping text and focus
		in := newFilterInput()
		in.SetValue(m.filter.input.Value())
		if m.filter.focused {
			in.Focus()
		}
		m.filter.input = in
	}
}

func NewModel(kind common.ListKind) Model {
	listModel := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	styleList(&listModel)
	listModel.SetShowHelp(false)
	listModel.SetShowStatusBar(false)
	listModel.SetShowFilter(false)
	listModel.SetShowPagination(false)
	listModel.DisableQuitKeybindings()
	listModel.InfiniteScrolling = true
	listModel.Title = common.ListTitle(kind)

	pager := paginator.New()
	pager.Type = paginator.Arabic
	pager.TotalPages = 1
	pager.Page = 0

	return Model{
		kind:       kind,
		list:       listModel,
		pager:      pager,
		state:      Initialized,
		request:    common.RootMediaRequestForListKind(kind, ""),
		pagination: PaginationState{CurrentPage: 1, history: []string{""}},
	}
}

func (m *Model) Kind() common.ListKind {
	return m.kind
}

func (m *Model) State() State {
	return m.state
}

func (m *Model) SelectedEntity() (common.Entity, bool) {
	item, ok := m.list.SelectedItem().(listItem)
	if !ok {
		return common.Entity{}, false
	}
	return item.entity, true
}

func (m *Model) Request() common.MediaRequest {
	return m.request
}

func (m *Model) SetTitle(title string) {
	m.list.Title = title
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
}
