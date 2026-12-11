// Package overlay is the shared centred list box used by the queue, the
// playlist picker and the output picker: a title, an optional type-to-filter
// input, sections of rows with a cursor, and a y/n confirm line.
//
// It is a plain value the app keeps in one field. While it is open the app
// feeds it every key press and renders View as a centred layer. It never
// closes itself: it emits CloseMsg and the app drops it.
package overlay

import (
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

// Row marks.
const (
	MarkContains = "✓"
	MarkCurrent  = "●"
)

type Row struct {
	ID    string // identifies the row to the feature, e.g. a URI
	Label string
	Mark  string // "", MarkContains or MarkCurrent
	Note  string // dim line under the box while the cursor is on this row
	Data  any    // feature payload, handed back untouched in the msgs
}

// Section is a group of rows under a header. An empty Header shows no header line.
// A Divider header is drawn dim, as a separator between blocks. Headers are
// never rows: the cursor skips them.
type Section struct {
	Header  string
	Divider bool
	Rows   []Row
}

type Config struct {
	ID     string // copied into every msg, so features can tell overlays apart
	Title  string
	Filter bool   // type-to-filter input; j/k/x/CloseKeys then type into it
	Empty  string // shown when there are no rows
	Hint   string // optional dim line at the bottom, e.g. "enter jump  x remove  esc close"
	// CloseKeys close the overlay besides esc (ignored when Filter is on).
	CloseKeys []string
}

// Msgs emitted by Update. Overlay is Config.ID.
type (
	SelectMsg struct { // enter on a row
		Overlay string
		Row     Row
	}
	RemoveMsg struct { // x on a row (no filter only)
		Overlay string
		Row     Row
	}
	ConfirmMsg struct { // y or n after Ask; Row is the row passed to Ask
		Overlay string
		Row     Row
		Yes     bool
	}
	CloseMsg struct{ Overlay string }
)

type Model struct {
	cfg      Config
	sections []Section
	filter   string
	cursor   int // index into the visible (filtered) rows
	asking   *ask
}

type ask struct {
	prompt string
	row    Row
}

func New(cfg Config, sections ...Section) *Model {
	return &Model{cfg: cfg, sections: sections}
}

func (m *Model) ID() string { return m.cfg.ID }

// HasFilter reports whether the overlay has a type-to-filter input, which
// then owns the keyboard.
func (m *Model) HasFilter() bool { return m.cfg.Filter }

// SetSections replaces the content, e.g. after a refresh. The cursor stays on
// the row with the same ID when it still exists.
func (m *Model) SetSections(sections ...Section) {
	var keep string
	if row, ok := m.Selected(); ok {
		keep = row.ID
	}
	m.sections = sections
	rows := m.visibleRows()
	m.cursor = max(0, min(m.cursor, len(rows)-1))
	if keep != "" {
		for i, r := range rows {
			if r.ID == keep {
				m.cursor = i
				break
			}
		}
	}
}

// Selected is the row under the cursor.
func (m *Model) Selected() (Row, bool) {
	rows := m.visibleRows()
	if m.cursor < 0 || m.cursor >= len(rows) {
		return Row{}, false
	}
	return rows[m.cursor], true
}

// Ask shows prompt as a y/n line. y emits ConfirmMsg{Yes: true}, n or esc
// ConfirmMsg{Yes: false}; every other key is ignored until then.
func (m *Model) Ask(prompt string, row Row) { m.asking = &ask{prompt, row} }

// Asking reports whether a y/n question is waiting for an answer.
func (m *Model) Asking() bool { return m.asking != nil }

func (m *Model) Filter() string { return m.filter }

// visibleRows are the rows matching the filter, in section order.
func (m *Model) visibleRows() []Row {
	var rows []Row
	for _, s := range m.sections {
		rows = append(rows, m.matching(s)...)
	}
	return rows
}

func (m *Model) matching(s Section) []Row {
	if m.filter == "" {
		return s.Rows
	}
	needle := strings.ToLower(m.filter)
	var out []Row
	for _, r := range s.Rows {
		if strings.Contains(strings.ToLower(r.Label), needle) {
			out = append(out, r)
		}
	}
	return out
}

// Update handles one key press and returns a cmd that delivers the resulting msg, if any.
func (m *Model) Update(msg tea.KeyPressMsg) tea.Cmd {
	k := msg.String()
	if m.asking != nil {
		return m.answer(k)
	}
	switch {
	case k == "esc", !m.cfg.Filter && contains(m.cfg.CloseKeys, k):
		return m.emit(CloseMsg{m.cfg.ID})
	case k == "up", k == "ctrl+p", !m.cfg.Filter && k == "k":
		m.move(-1)
	case k == "down", k == "ctrl+n", !m.cfg.Filter && k == "j":
		m.move(1)
	case k == "enter":
		if row, ok := m.Selected(); ok {
			return m.emit(SelectMsg{m.cfg.ID, row})
		}
	case !m.cfg.Filter && k == "x":
		if row, ok := m.Selected(); ok {
			return m.emit(RemoveMsg{m.cfg.ID, row})
		}
	case m.cfg.Filter:
		m.editFilter(k, msg.Text)
	}
	return nil
}

func (m *Model) answer(k string) tea.Cmd {
	var yes bool
	switch k {
	case "y", "Y":
		yes = true
	case "n", "N", "esc":
	default:
		return nil
	}
	row := m.asking.row
	m.asking = nil
	return m.emit(ConfirmMsg{m.cfg.ID, row, yes})
}

func (m *Model) move(delta int) {
	m.cursor = max(0, min(m.cursor+delta, len(m.visibleRows())-1))
}

func (m *Model) editFilter(k, text string) {
	switch {
	case k == "backspace":
		if _, size := utf8.DecodeLastRuneInString(m.filter); size > 0 {
			m.filter = m.filter[:len(m.filter)-size]
		}
	case k == "ctrl+u":
		m.filter = ""
	case text != "":
		m.filter += text
	default:
		return
	}
	m.cursor = 0
}

func (m *Model) emit(msg tea.Msg) tea.Cmd { return func() tea.Msg { return msg } }

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// SetEmpty changes the text shown when there are no rows.
func (m *Model) SetEmpty(s string) { m.cfg.Empty = s }
