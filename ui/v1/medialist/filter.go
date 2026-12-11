package medialist

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
)

// maxFullLoad is the largest list the filter fetches in full before filtering.
const maxFullLoad = 500

type filterState struct {
	on      bool
	focused bool
	loading bool // fetching the remaining pages
	full    bool // src holds every page
	src     []common.Entity
	input   textinput.Model
	// what was selected before filtering, to restore on clear
	prev      common.Entity
	hadPrev   bool
	prevIndex int
}

// matchScore reports whether query matches text (case-insensitive subsequence).
// Substring matches score lower (better), earlier ones best.
func matchScore(query, text string) (int, bool) {
	q, t := []rune(strings.ToLower(query)), []rune(strings.ToLower(text))
	if len(q) == 0 {
		return 0, true
	}
	if i := strings.Index(string(t), string(q)); i >= 0 {
		return len([]rune(string(t)[:i])), true
	}
	qi := 0
	for _, r := range t {
		if r == q[qi] {
			if qi++; qi == len(q) {
				return 1 << 20, true
			}
		}
	}
	return 0, false
}

// rankEntities keeps the entities matching query: substring matches first
// (earliest first), then subsequence matches, each group in original order.
func rankEntities(query string, src []common.Entity) []common.Entity {
	type scored struct {
		e common.Entity
		s int
	}
	var hits []scored
	for _, e := range src {
		if e.Name == "" {
			continue
		}
		if s, ok := matchScore(query, e.Name+" "+e.Desc); ok {
			hits = append(hits, scored{e, s})
		}
	}
	slices.SortStableFunc(hits, func(a, b scored) int { return a.s - b.s })
	out := make([]common.Entity, len(hits))
	for i, h := range hits {
		out[i] = h.e
	}
	return out
}

func (m *Model) FilterActive() bool  { return m.filter.on }
func (m *Model) FilterFocused() bool { return m.filter.focused }

// BeginFilter opens (or refocuses) the filter input.
func (m *Model) BeginFilter() tea.Cmd {
	if !m.filter.on {
		in := textinput.New()
		in.Prompt = "Filter: "
		in.Placeholder = "type to filter"
		in.CharLimit = 120
		prev, ok := m.SelectedEntity()
		m.filter = filterState{on: true, input: in, src: m.items, prev: prev, hadPrev: ok, prevIndex: m.list.Index()}
	}
	m.filter.focused = true
	return m.filter.input.Focus()
}

// NeedsFullLoad is true when other pages exist and the list is small enough to fetch them all.
func (m *Model) NeedsFullLoad() bool {
	p := m.pagination
	return m.filter.on && !m.filter.full && !m.filter.loading &&
		(p.HasNext || p.HasPrev) && p.TotalItems > 0 && p.TotalItems <= maxFullLoad
}

// FullLoadRequest starts fetching every page from the first, for the filter.
func (m *Model) FullLoadRequest() common.MediaRequest {
	m.filter.loading = true
	m.filter.src = nil
	r := m.request
	r.Cursor, r.Page, r.ShowLoading, r.Accumulate = "", 1, false, true
	return r
}

// AddFilterPage appends a fetched page; it returns the next request while more remain.
func (m *Model) AddFilterPage(entities []common.Entity, info common.PaginationInfo, req common.MediaRequest) (common.MediaRequest, bool) {
	if !m.filter.on || !m.filter.loading {
		return common.MediaRequest{}, false
	}
	m.filter.src = append(m.filter.src, entities...)
	if info.HasNext && info.NextCursor != "" {
		req.Cursor, req.Page = info.NextCursor, req.Page+1
		return req, true
	}
	m.filter.loading, m.filter.full = false, true
	m.applyFilter()
	return common.MediaRequest{}, false
}

// FilterKey feeds a key to the filter input and refilters.
func (m *Model) FilterKey(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.filter.input, cmd = m.filter.input.Update(msg)
	return tea.Batch(cmd, m.applyFilter())
}

// BlurFilter leaves the input but keeps the filter applied.
func (m *Model) BlurFilter() {
	m.filter.focused = false
	m.filter.input.Blur()
}

// ClearFilter drops the filter and restores the page list and the selection.
func (m *Model) ClearFilter() tea.Cmd {
	f := m.filter
	m.filter = filterState{}
	cmd := m.setEntities(m.items)
	m.Reselect(func(e common.Entity) bool {
		return f.hadPrev && e.ID == f.prev.ID && e.ContextURI == f.prev.ContextURI
	}, f.prevIndex)
	return cmd
}

func (m *Model) applyFilter() tea.Cmd {
	if !m.filter.on || m.filter.loading {
		return nil
	}
	cmd := m.setEntities(rankEntities(m.filter.input.Value(), m.filter.src))
	m.list.Select(0)
	return cmd
}

func (m Model) filterView() string {
	if !m.filter.on {
		return ""
	}
	if m.filter.focused {
		in := m.filter.input // a copy: fit the input to the list width
		in.SetWidth(max(1, m.width-4-1-lipgloss.Width(in.Prompt)-1))
		line := in.View()
		if m.filter.loading {
			line += lipgloss.NewStyle().Foreground(lipgloss.BrightBlack).Render("  Loading all…")
		}
		return " " + line
	}
	line := "Filter: " + m.filter.input.Value()
	if m.filter.loading {
		line += "  Loading all…"
	}
	return " " + lipgloss.NewStyle().Foreground(lipgloss.BrightBlack).Render(line)
}

func withFilterLine(line, body string) string {
	if line == "" {
		return body
	}
	return line + "\n" + body
}
