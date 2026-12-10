// Package fakewebapi is a fake Spotify Web API for tests. It serves small
// embedded fixtures with offset/limit paging and records every request.
package fakewebapi

import (
	"context"
	"embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/spotify"
	spotifyapi "github.com/zmb3/spotify/v2"
)

//go:embed testdata/*.json
var fixtures embed.FS

type Server struct {
	srv *httptest.Server
	mux *http.ServeMux

	mu       sync.Mutex
	routes   map[string]http.HandlerFunc
	requests []*http.Request
}

// New starts the fake server; it is closed when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{mux: http.NewServeMux(), routes: map[string]http.HandlerFunc{}}

	s.Handle("GET /me", s.object("me"))
	s.Handle("GET /me/playlists", s.page("playlists"))
	s.Handle("GET /me/tracks", s.page("saved_tracks"))
	s.Handle("GET /me/albums", s.page("saved_albums"))
	s.Handle("GET /me/following", s.followedArtists)
	// ponytail: every playlist/album/artist id gets the same fixture; key by {id} when a test needs distinct data.
	s.Handle("GET /playlists/{id}/tracks", s.page("playlist_tracks"))
	s.Handle("GET /albums/{id}/tracks", s.page("album_tracks"))
	s.Handle("GET /artists/{id}/albums", s.page("artist_albums"))
	s.Handle("GET /search", s.search)

	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests = append(s.requests, r.Clone(context.Background()))
		s.mu.Unlock()
		s.mux.ServeHTTP(w, r)
	}))
	t.Cleanup(s.srv.Close)
	return s
}

// Handle registers h for pattern (http.ServeMux syntax), replacing any
// existing handler for exactly that pattern.
func (s *Server) Handle(pattern string, h http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.routes[pattern]; !ok {
		s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			s.mu.Lock()
			h := s.routes[pattern]
			s.mu.Unlock()
			h(w, r)
		})
	}
	s.routes[pattern] = h
}

// Requests returns a copy of every request received so far, in order.
func (s *Server) Requests() []*http.Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*http.Request(nil), s.requests...)
}

// Client returns the app's real Web API wrapper pointed at this server.
func (s *Server) Client() *spotify.SpotifyClient {
	return spotify.NewFromAPIClient(spotifyapi.New(s.srv.Client(), spotifyapi.WithBaseURL(s.srv.URL+"/")))
}

func load[T any](name string) T {
	var v T
	b, err := fixtures.ReadFile("testdata/" + name + ".json")
	if err == nil {
		err = json.Unmarshal(b, &v)
	}
	if err != nil {
		panic("fakewebapi: fixture " + name + ": " + err.Error())
	}
	return v
}

func (s *Server) object(name string) http.HandlerFunc {
	v := load[json.RawMessage](name)
	return func(w http.ResponseWriter, r *http.Request) { writeJSON(w, v) }
}

func (s *Server) page(name string) http.HandlerFunc {
	items := load[[]json.RawMessage](name)
	return func(w http.ResponseWriter, r *http.Request) { writeJSON(w, slice(r, items)) }
}

func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	all := load[map[string][]json.RawMessage]("search")
	typ := r.URL.Query().Get("type") // the app searches one type at a time
	key := typ + "s"
	if _, ok := all[key]; !ok {
		http.Error(w, "unknown search type "+typ, http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{key: slice(r, all[key])})
}

// followedArtists pages by the "after" cursor (an artist id), as Spotify does.
func (s *Server) followedArtists(w http.ResponseWriter, r *http.Request) {
	items := load[[]map[string]any]("followed_artists")
	q := r.URL.Query()
	start := 0
	if after := q.Get("after"); after != "" {
		for i, it := range items {
			if it["id"] == after {
				start = i + 1
			}
		}
	}
	end := min(start+atoi(q.Get("limit"), 20), len(items))
	cursors := map[string]string{}
	if end < len(items) {
		cursors["after"] = items[end-1]["id"].(string)
	}
	writeJSON(w, map[string]any{"artists": map[string]any{
		"items": items[start:end], "limit": end - start, "total": len(items), "cursors": cursors,
	}})
}

func slice(r *http.Request, items []json.RawMessage) map[string]any {
	q := r.URL.Query()
	offset := min(atoi(q.Get("offset"), 0), len(items))
	limit := atoi(q.Get("limit"), 20)
	end := min(offset+limit, len(items))
	return map[string]any{"items": items[offset:end], "offset": offset, "limit": limit, "total": len(items)}
}

func atoi(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil && n >= 0 {
		return n
	}
	return def
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
