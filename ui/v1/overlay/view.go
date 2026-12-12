package overlay

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/theme"
)

const (
	maxInnerWidth = 56
	minInnerWidth = 24
)

// Styles are built per render so they follow the current theme.
func borderStyle() lipgloss.Style {
	return lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(theme.Current().AccentDim).Padding(0, 1)
}
func titleStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(theme.Current().Title)
}
func headerStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(theme.Current().Accent)
}
func cursorStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(theme.Current().Accent)
}
func dimStyle() lipgloss.Style { return lipgloss.NewStyle().Foreground(theme.Current().Muted) }

// View renders the box for a terminal of maxW x maxH cells; place it with a
// centred layer. Long lists scroll to keep the cursor in view.
func (m *Model) View(maxW, maxH int) string {
	inner := max(minInnerWidth, min(maxInnerWidth, maxW-6))

	head := []string{titleStyle().Render(m.cfg.Title)}
	if m.cfg.Filter {
		head = append(head, dimStyle().Render("Filter: ")+m.filter+"▏")
	}
	head = append(head, "")

	var foot []string
	switch {
	case m.asking != nil:
		foot = []string{"", m.asking.prompt + " y/n"}
	case m.cfg.Hint != "":
		foot = []string{"", dimStyle().Render(m.cfg.Hint)}
		if row, ok := m.Selected(); ok && row.Note != "" {
			foot = []string{"", dimStyle().Render(row.Note), dimStyle().Render(m.cfg.Hint)}
		}
	}

	body, cursorLine := m.bodyLines()
	budget := max(3, maxH-len(head)-len(foot)-4) // 4: border and padding rows, plus slack
	if len(body) > budget {
		start := max(0, min(cursorLine-budget/2, len(body)-budget))
		body = body[start : start+budget]
	}

	lines := append(append(head, body...), foot...)
	for i, l := range lines {
		lines[i] = ansi.Truncate(l, inner, "…")
	}
	return borderStyle().Width(inner + 4).Render(strings.Join(lines, "\n"))
}

// bodyLines renders sections and rows, and reports which line holds the cursor.
func (m *Model) bodyLines() (lines []string, cursorLine int) {
	idx := 0
	for _, s := range m.sections {
		rows := m.matching(s)
		if len(rows) == 0 {
			continue
		}
		if s.Header != "" {
			style := headerStyle()
			if s.Divider {
				style = dimStyle()
			}
			lines = append(lines, style.Render(s.Header))
		}
		for _, r := range rows {
			prefix, mark := "  ", "  "
			label := r.Label
			if r.Mark != "" {
				mark = r.Mark + " "
			}
			if idx == m.cursor {
				cursorLine = len(lines)
				prefix = "> "
				label = cursorStyle().Render(label)
			}
			lines = append(lines, prefix+mark+label)
			idx++
		}
	}
	if len(lines) == 0 {
		text := m.cfg.Empty
		if m.filter != "" {
			text = "No matches"
		}
		lines = []string{dimStyle().Render(text)}
	}
	return lines, cursorLine
}
