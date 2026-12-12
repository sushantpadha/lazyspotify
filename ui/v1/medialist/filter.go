package medialist

import (
	"slices"
	"strings"
	"sync/atomic"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dubeyKartikay/lazyspotify/core/textutil"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/theme"
)

// maxFullLoad is the largest list the filter fetches in full before filtering.
const maxFullLoad = 500

// filterTokens hands out one token per full-load run.
var filterTokens atomic.Uint64

type filterState struct {
	on      bool
	focused bool
	loading bool   // fetching the remaining pages
	full    bool   // src holds every page
	token   uint64 // the full-load run whose pages are accepted
	src     []common.Entity
	acc     []common.Entity // pages fetched so far by the run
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

// descScore ranks a description-only match between name substrings and name subsequences.
const descScore = 1 << 19

// rankEntities keeps the entities matching query: substring matches first
// (earliest first), then subsequence matches, each group in original order.
// Names match as a subsequence; descriptions only as a substring.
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
		s, ok := matchScore(query, e.Name)
		if !ok && strings.Contains(strings.ToLower(e.Desc), strings.ToLower(query)) {
			s, ok = descScore, true
		}
		if ok {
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

func sameEntity(a, b common.Entity) bool { return a.ID == b.ID && a.ContextURI == b.ContextURI }

func (m *Model) FilterActive() bool  { return m.filter.on }
func (m *Model) FilterFocused() bool { return m.filter.focused }

func newFilterInput() textinput.Model {
	in := textinput.New()
	in.Prompt = "Filter: "
	in.Placeholder = "type to filter"
	in.CharLimit = 120
	theme.Current().StyleInput(&in)
	return in
}

// BeginFilter opens (or refocuses) the filter input.
func (m *Model) BeginFilter() tea.Cmd {
	if !m.filter.on {
		in := newFilterInput()
		prev, ok := m.SelectedEntity()
		m.filter = filterState{on: true, input: in, src: m.items, prev: prev, hadPrev: ok, prevIndex: m.list.Index()}
		if m.fullSrc != nil { // esc, f again: reuse the pages already fetched
			m.filter.src, m.filter.full = m.fullSrc, true
		}
	}
	m.filter.focused = true
	return m.filter.input.Focus()
}

// NeedsFullLoad is true when other pages exist and the list is small enough to
// fetch them all. Search results are never fetched in full: the filter does
// not call Spotify search.
func (m *Model) NeedsFullLoad() bool {
	p := m.pagination
	return m.filter.on && !m.filter.full && !m.filter.loading && m.request.Query == "" &&
		(p.HasNext || p.HasPrev) && p.TotalItems > 0 && p.TotalItems <= maxFullLoad
}

// FullLoadRequest starts fetching every page from the first, for the filter.
// Rows already loaded stay filterable until the first page of the run arrives.
func (m *Model) FullLoadRequest() common.MediaRequest {
	m.filter.loading = true
	m.filter.acc = nil
	m.filter.token = filterTokens.Add(1)
	r := m.request
	r.Cursor, r.Page, r.ShowLoading, r.Accumulate = "", 1, false, true
	r.FilterToken = m.filter.token
	return r
}

// OwnsFilterRequest reports whether req is a page of this list's current full-load run.
func (m *Model) OwnsFilterRequest(req common.MediaRequest) bool {
	return m.filter.on && m.filter.loading && m.filter.token == req.FilterToken
}

// AddFilterPage appends a fetched page; it returns the next request while more remain.
func (m *Model) AddFilterPage(entities []common.Entity, info common.PaginationInfo, req common.MediaRequest) (common.MediaRequest, bool) {
	if !m.OwnsFilterRequest(req) {
		return common.MediaRequest{}, false
	}
	m.filter.acc = append(m.filter.acc, entities...)
	m.filter.src = m.filter.acc
	if info.HasNext && info.NextCursor != "" {
		m.applyFilter(true)
		req.Cursor, req.Page = info.NextCursor, req.Page+1
		return req, true
	}
	m.filter.loading, m.filter.full = false, true
	m.fullSrc = m.filter.src
	m.applyFilter(true)
	return common.MediaRequest{}, false
}

// FilterLoadFailed ends a full-load run that hit an error and filters what arrived.
func (m *Model) FilterLoadFailed(req common.MediaRequest) {
	if m.OwnsFilterRequest(req) {
		m.filter.loading = false
		m.applyFilter(true)
	}
}

// FilterKey feeds a key to the filter input and refilters.
func (m *Model) FilterKey(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.filter.input, cmd = m.filter.input.Update(msg)
	return tea.Batch(cmd, m.applyFilter(false))
}

// BlurFilter leaves the input but keeps the filter applied.
func (m *Model) BlurFilter() {
	m.filter.focused = false
	m.filter.input.Blur()
}

// ClearFilter drops the filter and restores the page list. The cursor goes to
// the item highlighted in the filtered view, else the one selected before filtering.
func (m *Model) ClearFilter() tea.Cmd {
	f := m.filter
	cur, hadCur := m.SelectedEntity()
	m.filter = filterState{}
	cmd := m.setEntities(m.items)
	if !hadCur || !m.Reselect(func(e common.Entity) bool { return sameEntity(e, cur) }, -1) {
		m.Reselect(func(e common.Entity) bool { return f.hadPrev && sameEntity(e, f.prev) }, f.prevIndex)
	}
	return cmd
}

// applyFilter shows the rows of src that match. keep leaves the cursor on the
// selected row when it still matches; otherwise it goes to the top.
func (m *Model) applyFilter(keep bool) tea.Cmd {
	if !m.filter.on {
		return nil
	}
	cur, hadCur := m.SelectedEntity()
	cmd := m.setEntities(rankEntities(m.filter.input.Value(), m.filter.src))
	m.list.Select(0)
	if keep && hadCur {
		m.Reselect(func(e common.Entity) bool { return sameEntity(e, cur) }, 0)
	}
	return cmd
}

const loadingSuffix = "  Loading all…"

func (m Model) filterView() string {
	if !m.filter.on {
		return ""
	}
	avail := max(1, m.width-4-1) // the list width less the leading space
	dim := lipgloss.NewStyle().Foreground(theme.Current().Muted)
	suffix := ""
	if m.filter.loading {
		suffix = loadingSuffix
	}
	if m.filter.focused {
		in := m.filter.input // a copy: fit the input to the list width
		in.SetWidth(max(1, avail-lipgloss.Width(in.Prompt)-1-textutil.Width(suffix)))
		line := in.View()
		if suffix != "" {
			line += dim.Render(suffix)
		}
		return " " + textutil.Truncate(line, avail)
	}
	return " " + dim.Render(textutil.Truncate("Filter: "+m.filter.input.Value()+suffix, avail))
}

func withFilterLine(line, body string) string {
	if line == "" {
		return body
	}
	return line + "\n" + body
}
