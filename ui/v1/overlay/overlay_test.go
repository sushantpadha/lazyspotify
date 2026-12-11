package overlay

import (
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

var update = flag.Bool("update", false, "rewrite testdata/*.golden files")

func press(m *Model, k string) tea.Msg {
	key := tea.Key{Code: []rune(k)[0], Text: k}
	switch k {
	case "enter":
		key = tea.Key{Code: tea.KeyEnter}
	case "esc":
		key = tea.Key{Code: tea.KeyEscape}
	case "up":
		key = tea.Key{Code: tea.KeyUp}
	case "down":
		key = tea.Key{Code: tea.KeyDown}
	case "backspace":
		key = tea.Key{Code: tea.KeyBackspace}
	case "space":
		key = tea.Key{Code: tea.KeySpace, Text: " "}
	}
	cmd := m.Update(tea.KeyPressMsg(key))
	if cmd == nil {
		return nil
	}
	return cmd()
}

func typeText(m *Model, s string) {
	for _, r := range s {
		press(m, string(r))
	}
}

func queueSections() []Section {
	return []Section{
		{Header: "Next up", Rows: []Row{{ID: "q1", Label: "Song One — Artist"}, {ID: "q2", Label: "Song Two — Artist"}}},
		{Header: "Next from Mix", Rows: []Row{{ID: "c1", Label: "Ctx Song — Band"}}},
	}
}

func picker() *Model {
	return New(Config{ID: "playlist", Title: "Add to playlist", Filter: true, Empty: "No playlists"}, Section{Rows: []Row{
		{ID: "p1", Label: "Road Trip", Mark: MarkContains},
		{ID: "p2", Label: "Workout"},
		{ID: "p3", Label: "Chill road mix"},
	}})
}

func TestCursorMovesAndStaysInBounds(t *testing.T) {
	m := New(Config{ID: "queue", Title: "Queue"}, queueSections()...)
	sel := func() string { r, _ := m.Selected(); return r.ID }

	press(m, "up")
	if sel() != "q1" {
		t.Fatalf("up at top: %s", sel())
	}
	for _, k := range []string{"j", "down", "j", "j", "down"} {
		press(m, k)
	}
	if sel() != "c1" {
		t.Fatalf("down past the end: %s, want the last row c1", sel())
	}
	press(m, "k")
	if sel() != "q2" {
		t.Fatalf("k: %s", sel())
	}
}

func TestEnterXAndCloseEmitMsgs(t *testing.T) {
	m := New(Config{ID: "queue", Title: "Queue", CloseKeys: []string{"Q"}}, queueSections()...)
	press(m, "down")
	row := Row{ID: "q2", Label: "Song Two — Artist"}

	if got := press(m, "enter"); !reflect.DeepEqual(got, SelectMsg{"queue", row}) {
		t.Fatalf("enter = %#v", got)
	}
	if got := press(m, "x"); !reflect.DeepEqual(got, RemoveMsg{"queue", row}) {
		t.Fatalf("x = %#v", got)
	}
	for _, k := range []string{"esc", "Q"} {
		if got := press(m, k); !reflect.DeepEqual(got, CloseMsg{"queue"}) {
			t.Fatalf("%s = %#v", k, got)
		}
	}
	if got := press(m, "a"); got != nil {
		t.Fatalf("unbound key emitted %#v", got)
	}
}

func TestEmptyOverlayEmitsNoSelection(t *testing.T) {
	m := New(Config{ID: "queue", Title: "Queue", Empty: "Nothing queued"})
	if press(m, "enter") != nil || press(m, "x") != nil {
		t.Fatal("empty overlay emitted a msg")
	}
	if v := m.View(80, 24); !strings.Contains(v, "Nothing queued") {
		t.Fatalf("view lacks empty text:\n%s", v)
	}
}

func TestFilterIsCaseInsensitiveSubstringAndTypesJKX(t *testing.T) {
	m := picker()
	typeText(m, "ROAD")
	if m.Filter() != "ROAD" {
		t.Fatalf("filter = %q", m.Filter())
	}
	rows := m.visibleRows()
	if len(rows) != 2 || rows[0].ID != "p1" || rows[1].ID != "p3" {
		t.Fatalf("rows = %+v", rows)
	}
	press(m, "down")
	if r, _ := m.Selected(); r.ID != "p3" {
		t.Fatalf("selected %s, want p3", r.ID)
	}

	press(m, "backspace")
	press(m, "backspace")
	press(m, "backspace")
	press(m, "backspace")
	typeText(m, "xy")
	if m.Filter() != "xy" {
		t.Fatalf("x with a filter input must type, filter = %q", m.Filter())
	}
	if len(m.visibleRows()) != 0 {
		t.Fatalf("rows for 'xy' = %+v", m.visibleRows())
	}
	if v := m.View(80, 24); !strings.Contains(v, "No matches") {
		t.Fatalf("view lacks no-match text:\n%s", v)
	}
	if press(m, "enter") != nil {
		t.Fatal("enter on no rows emitted a msg")
	}
}

func TestFilterKeepsSectionsOnlyWithMatches(t *testing.T) {
	m := New(Config{ID: "q", Title: "Queue", Filter: true}, queueSections()...)
	typeText(m, "ctx")
	v := ansi.Strip(m.View(80, 24))
	if strings.Contains(v, "Next up") || !strings.Contains(v, "Next from Mix") || !strings.Contains(v, "Ctx Song") {
		t.Fatalf("view:\n%s", v)
	}
}

func TestEscClosesEvenWithFilter(t *testing.T) {
	m := picker()
	typeText(m, "a")
	if got := press(m, "esc"); !reflect.DeepEqual(got, CloseMsg{"playlist"}) {
		t.Fatalf("esc = %#v", got)
	}
}

func TestConfirmFlow(t *testing.T) {
	m := picker()
	row, _ := m.Selected()
	m.Ask("Already in Road Trip, add again?", row)
	if v := ansi.Strip(m.View(80, 24)); !strings.Contains(v, "Already in Road Trip, add again? y/n") {
		t.Fatalf("view lacks prompt:\n%s", v)
	}
	// other keys, including enter and typing, do nothing while asking
	for _, k := range []string{"enter", "down", "a", "x"} {
		if got := press(m, k); got != nil {
			t.Fatalf("%s while asking emitted %#v", k, got)
		}
	}
	if m.Filter() != "" {
		t.Fatalf("typing leaked into the filter: %q", m.Filter())
	}
	if got := press(m, "y"); !reflect.DeepEqual(got, ConfirmMsg{"playlist", row, true}) {
		t.Fatalf("y = %#v", got)
	}
	if got := press(m, "enter"); got == nil {
		t.Fatal("enter after the answer should select again")
	}
	m.Ask("again?", row)
	if got := press(m, "n"); !reflect.DeepEqual(got, ConfirmMsg{"playlist", row, false}) {
		t.Fatalf("n = %#v", got)
	}
	m.Ask("again?", row)
	if got := press(m, "esc"); !reflect.DeepEqual(got, ConfirmMsg{"playlist", row, false}) {
		t.Fatalf("esc while asking = %#v, want a no, not a close", got)
	}
}

func TestSetSectionsKeepsCursorOnSameRow(t *testing.T) {
	m := New(Config{ID: "queue", Title: "Queue"}, queueSections()...)
	press(m, "down")
	m.SetSections(Section{Rows: []Row{{ID: "new"}, {ID: "q2"}}})
	if r, _ := m.Selected(); r.ID != "q2" {
		t.Fatalf("selected %s, want q2", r.ID)
	}
	m.SetSections(Section{Rows: []Row{{ID: "only"}}})
	if r, _ := m.Selected(); r.ID != "only" {
		t.Fatalf("selected %s, want clamped to only", r.ID)
	}
}

func TestLongListScrollsToCursor(t *testing.T) {
	var rows []Row
	for i := range 40 {
		rows = append(rows, Row{ID: string(rune('A' + i%26)), Label: strings.Repeat("row", 1) + string(rune('a'+i%26)) + string(rune('0'+i/10)) + string(rune('0'+i%10))})
	}
	m := New(Config{ID: "x", Title: "Long"}, Section{Rows: rows})
	for range 30 {
		press(m, "down")
	}
	v := ansi.Strip(m.View(80, 20))
	if !strings.Contains(v, "> ") || !strings.Contains(v, rows[30].Label) {
		t.Fatalf("cursor row missing from view:\n%s", v)
	}
	if h := strings.Count(v, "\n") + 1; h > 20 {
		t.Fatalf("view is %d lines tall, terminal has 20:\n%s", h, v)
	}
}

func TestViewGolden(t *testing.T) {
	q := New(Config{ID: "queue", Title: "Queue", Hint: "enter jump  x remove  esc close"}, queueSections()...)
	press(q, "down")
	p := picker()
	typeText(p, "road")
	asking := picker()
	row, _ := asking.Selected()
	asking.Ask("Already in Road Trip, add again?", row)
	output := New(Config{ID: "output", Title: "Output device", Empty: "No devices"}, Section{Rows: []Row{
		{ID: "", Label: "System default"}, {ID: "hdmi", Label: "HDMI", Mark: MarkCurrent},
	}})
	empty := New(Config{ID: "queue", Title: "Queue", Empty: "Nothing queued"})

	for name, m := range map[string]*Model{"queue": q, "picker_filtered": p, "picker_confirm": asking, "output": output, "empty": empty} {
		t.Run(name, func(t *testing.T) { assertGolden(t, name, ansi.Strip(m.View(80, 24))) })
	}
}

func assertGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden (run with -update to create): %v", err)
	}
	if got != string(want) {
		t.Errorf("%s mismatch (run with -update)\n--- got ---\n%s\n--- want ---\n%s", path, got, want)
	}
}
