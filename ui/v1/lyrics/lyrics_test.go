package lyrics

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	core "github.com/dubeyKartikay/lazyspotify/core/lyrics"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

const bold = "\x1b[1m"

type fakeProvider struct {
	res   core.Result
	err   error
	calls int
}

func (f *fakeProvider) Get(context.Context, core.Query) (core.Result, error) {
	f.calls++
	return f.res, f.err
}

func synced() core.Result {
	return core.Result{Found: true, Synced: true, Lines: []core.Line{
		{AtMs: 1000, Text: "one"}, {AtMs: 2000, Text: "two"}, {AtMs: 3000, Text: "three"},
		{AtMs: 4000, Text: "four"}, {AtMs: 5000, Text: "five"},
	}}
}

// setOn flips lyrics.enabled for the test.
func setOn(t *testing.T, on bool) {
	t.Helper()
	cfg := utils.GetConfig()
	cfg.Lyrics.Enabled = on
	t.Cleanup(utils.SetConfig(cfg))
}

func loaded(t *testing.T, res core.Result) *Model {
	t.Helper()
	setOn(t, true)
	m := &Model{provider: &fakeProvider{res: res}}
	m.load(core.Query{URI: "u"}, res)
	return m
}

func TestSyncedHighlightsAndCentres(t *testing.T) {
	m := loaded(t, synced())
	out := m.View(20, 6, 2500) // 5 body rows, current "two" in the middle (row index 2)
	rows := strings.Split(out, "\n")
	if len(rows) != 6 {
		t.Fatalf("%d rows:\n%s", len(rows), out)
	}
	body := rows[1:]
	if got := strings.TrimSpace(ansi.Strip(body[2])); got != "two" {
		t.Fatalf("middle row = %q\n%s", got, out)
	}
	if !strings.Contains(body[2], bold) {
		t.Fatalf("current line not bold: %q", body[2])
	}
	for i, r := range body {
		if i != 2 && strings.Contains(r, bold) {
			t.Fatalf("row %d bold: %q", i, r)
		}
	}
	if strings.TrimSpace(ansi.Strip(body[1])) != "one" || strings.TrimSpace(ansi.Strip(body[3])) != "three" {
		t.Fatalf("neighbours wrong:\n%s", ansi.Strip(out))
	}
}

func TestSyncedBeforeFirstLineHighlightsNothing(t *testing.T) {
	out := loaded(t, synced()).View(20, 6, 0)
	if strings.Contains(out, bold) {
		t.Fatalf("highlighted before the first line:\n%s", out)
	}
}

func TestLongLinesTruncated(t *testing.T) {
	res := core.Result{Found: true, Synced: true, Lines: []core.Line{{AtMs: 0, Text: strings.Repeat("w", 50)}}}
	for _, r := range strings.Split(loaded(t, res).View(20, 5, 0), "\n") {
		if w := ansi.StringWidth(r); w > 20 {
			t.Fatalf("row width %d: %q", w, r)
		}
	}
}

func TestPlainScrolls(t *testing.T) {
	res := core.Result{Found: true}
	for _, s := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		res.Lines = append(res.Lines, core.Line{Text: s})
	}
	m := loaded(t, res)
	first := func() string { return strings.TrimSpace(ansi.Strip(strings.Split(m.View(10, 5, 0), "\n")[1])) }
	if first() != "a" {
		t.Fatalf("not from the top: %q", first())
	}
	if !m.Scroll(1) || first() == "a" {
		t.Fatal("did not scroll down")
	}
	for range 10 {
		m.Scroll(1)
	}
	if got := ansi.Strip(m.View(10, 5, 0)); !strings.Contains(got, "h") {
		t.Fatalf("did not reach the end:\n%s", got)
	}
	for range 10 {
		m.Scroll(-1)
	}
	if first() != "a" {
		t.Fatal("did not return to the top")
	}
}

func TestSyncedDoesNotScroll(t *testing.T) {
	if loaded(t, synced()).Scroll(1) {
		t.Fatal("synced lyrics handled a scroll")
	}
}

func TestNoLyricsAndHiding(t *testing.T) {
	m := loaded(t, core.Result{})
	if got := ansi.Strip(m.View(20, 5, 0)); !strings.Contains(got, "no lyrics") {
		t.Fatalf("missing 'no lyrics':\n%s", got)
	}
	if m.View(20, 2, 0) != "" {
		t.Fatal("shown with under 3 rows")
	}
	setOn(t, false)
	if m.View(20, 5, 0) != "" {
		t.Fatal("shown while off")
	}
}

func TestStaleResponseIgnored(t *testing.T) {
	t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
	setOn(t, true)
	p := &fakeProvider{res: synced()}
	m := &Model{provider: p}
	cmdA := m.OnMetadata(core.Query{URI: "a"})
	cmdB := m.OnMetadata(core.Query{URI: "b"})
	if cmdA == nil || cmdB == nil {
		t.Fatal("expected fetch cmds")
	}
	m.Update(cmdA()) // track a answers after the track changed to b
	if m.state != loading {
		t.Fatalf("stale result applied: state %v", m.state)
	}
	m.Update(cmdB())
	if m.state != ready {
		t.Fatalf("state %v", m.state)
	}
}

func TestMetadataFetchRules(t *testing.T) {
	t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
	setOn(t, true)
	p := &fakeProvider{err: errors.New("offline")}
	m := &Model{provider: p}
	q := core.Query{URI: "a"}
	cmd := m.OnMetadata(q)
	if m.OnMetadata(q) != nil {
		t.Fatal("refetched while loading")
	}
	m.Update(cmd())
	if m.state != failed {
		t.Fatalf("state %v", m.state)
	}
	if m.OnMetadata(q) == nil {
		t.Fatal("no retry after a network error")
	}
	setOn(t, false)
	if m.OnMetadata(core.Query{URI: "b"}) != nil {
		t.Fatal("fetched while off")
	}
	setOn(t, true)
	if m.Refresh() == nil { // switching on fetches for the current track
		t.Fatal("refresh on did not fetch")
	}
}
