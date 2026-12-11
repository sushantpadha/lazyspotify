package lyrics

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
)

func TestParseLRC(t *testing.T) {
	src := "[ar:Someone]\n[offset:+500]\n\n[00:10.50]first\n[00:20][01:05.5]chorus\nno timestamp\n[00:30.123]\n[bad]x\n"
	got := ParseLRC(src)
	want := []Line{
		{AtMs: 10000, Text: "first"},
		{AtMs: 19500, Text: "chorus"},
		{AtMs: 29623, Text: ""},
		{AtMs: 65000, Text: "chorus"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestParseLRCNegativeOffsetAndClamp(t *testing.T) {
	got := ParseLRC("[offset:-1000]\n[00:00.20]a\n")
	if len(got) != 1 || got[0].AtMs != 1200 {
		t.Fatalf("got %+v", got)
	}
	got = ParseLRC("[offset:500]\n[00:00.20]a\n")
	if len(got) != 1 || got[0].AtMs != 0 {
		t.Fatalf("clamp: %+v", got)
	}
}

func TestParseLRCPlainTextHasNoLines(t *testing.T) {
	if got := ParseLRC("just words\nmore words"); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestCurrent(t *testing.T) {
	lines := []Line{{AtMs: 1000}, {AtMs: 2000}, {AtMs: 3000}}
	for pos, want := range map[int]int{0: -1, 999: -1, 1000: 0, 2500: 1, 3000: 2, 99999: 2} {
		if got := Current(lines, pos); got != want {
			t.Errorf("Current(%d) = %d, want %d", pos, got, want)
		}
	}
}

type counting struct {
	n atomic.Int32
	h http.HandlerFunc
}

func (c *counting) ServeHTTP(w http.ResponseWriter, r *http.Request) { c.n.Add(1); c.h(w, r) }

func newClient(t *testing.T, h http.HandlerFunc) (*LRCLIB, *counting) {
	t.Helper()
	c := &counting{h: h}
	srv := httptest.NewServer(c)
	t.Cleanup(srv.Close)
	return &LRCLIB{BaseURL: srv.URL}, c
}

var query = Query{URI: "spotify:track:abc", Title: "Song", Artist: "Artist", Album: "Album", DurationSec: 183}

func TestLRCLIBSynced(t *testing.T) {
	p, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/api/get" || q.Get("track_name") != "Song" || q.Get("artist_name") != "Artist" ||
			q.Get("album_name") != "Album" || q.Get("duration") != "183" {
			t.Errorf("bad request %s", r.URL)
		}
		if ua := r.Header.Get("User-Agent"); ua != UserAgent {
			t.Errorf("user agent %q", ua)
		}
		w.Write([]byte(`{"syncedLyrics":"[00:01.00]one\n[00:02.00]two","plainLyrics":"one\ntwo"}`))
	})
	res, err := p.Get(context.Background(), query)
	if err != nil || !res.Found || !res.Synced || len(res.Lines) != 2 || res.Lines[1].AtMs != 2000 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}

func TestLRCLIBPlainOnly(t *testing.T) {
	p, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"syncedLyrics":null,"plainLyrics":"alpha\nbeta\n\ngamma"}`))
	})
	res, err := p.Get(context.Background(), query)
	if err != nil || !res.Found || res.Synced || len(res.Lines) != 4 || res.Lines[2].Text != "" || res.Lines[3].Text != "gamma" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}

func TestLRCLIBInstrumentalIsNotFound(t *testing.T) {
	p, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"instrumental":true,"syncedLyrics":null,"plainLyrics":null}`))
	})
	if _, err := p.Get(context.Background(), query); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestLRCLIBStatus(t *testing.T) {
	p, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) })
	if _, err := p.Get(context.Background(), query); !errors.Is(err, ErrNotFound) {
		t.Fatalf("404: err = %v", err)
	}
	p, _ = newClient(t, func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", 500) })
	if _, err := p.Get(context.Background(), query); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("500: err = %v", err)
	}
}

func TestLookupCachesFoundAndNotFound(t *testing.T) {
	t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
	p, calls := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("track_name") == "Missing" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`{"syncedLyrics":"[00:01.00]one"}`))
	})
	missing := query
	missing.URI, missing.Title = "spotify:track:gone", "Missing"
	for range 2 {
		if res, err := Lookup(context.Background(), p, query); err != nil || !res.Found {
			t.Fatalf("found: %+v %v", res, err)
		}
		if res, err := Lookup(context.Background(), p, missing); err != nil || res.Found {
			t.Fatalf("missing: %+v %v", res, err)
		}
	}
	if n := calls.n.Load(); n != 2 {
		t.Fatalf("%d requests, want 2 (second round served from cache)", n)
	}
}

func TestLookupDoesNotCacheErrors(t *testing.T) {
	t.Setenv("LAZYSPOTIFY_STATE_DIR", t.TempDir())
	fail := true
	p, calls := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if fail {
			http.Error(w, "down", 503)
			return
		}
		w.Write([]byte(`{"plainLyrics":"hi"}`))
	})
	if _, err := Lookup(context.Background(), p, query); err == nil {
		t.Fatal("want error")
	}
	fail = false
	if res, err := Lookup(context.Background(), p, query); err != nil || !res.Found {
		t.Fatalf("retry: %+v %v", res, err)
	}
	if calls.n.Load() != 2 {
		t.Fatal("error was cached")
	}
}

func TestByName(t *testing.T) {
	if _, ok := ByName("lrclib").(*LRCLIB); !ok {
		t.Fatal("lrclib")
	}
	if _, ok := ByName("").(*LRCLIB); !ok {
		t.Fatal("empty falls back to lrclib")
	}
}
