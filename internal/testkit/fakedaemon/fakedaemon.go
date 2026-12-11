// Package fakedaemon is a fake go-librespot API server for tests.
package fakedaemon

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

// Request is one recorded HTTP call. Body is the decoded JSON object, nil if
// the request had no body or it was not a JSON object; Raw always holds the bytes.
type Request struct {
	Method string
	Path   string
	Query  url.Values
	Body   map[string]any
	Raw    []byte
}

type Server struct {
	t      testing.TB
	srv    *httptest.Server
	done   chan struct{}
	mu     sync.Mutex
	reqs   []Request
	status map[string]int
	conns  map[*websocket.Conn]struct{}
	tracks []models.ResolvedTrack
	lib    libState // see library.go
}

// New starts a fake daemon; it is closed via t.Cleanup.
func New(t testing.TB) *Server {
	s := &Server{t: t, done: make(chan struct{}), status: map[string]int{}, conns: map[*websocket.Conn]struct{}{}}
	s.srv = httptest.NewServer(http.HandlerFunc(s.handle))
	t.Cleanup(func() {
		close(s.done)
		s.srv.Close()
	})
	return s
}

func (s *Server) URL() string { return s.srv.URL }

// SetResolvedTracks makes /resolver/tracks return tracks (one page) for any uri.
func (s *Server) SetResolvedTracks(tracks []models.ResolvedTrack) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tracks = tracks
}

// Requests returns a copy of the recorded requests (not /events).
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.reqs...)
}

// Reset clears recorded requests and forced statuses.
func (s *Server) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reqs = nil
	s.status = map[string]int{}
}

// SetStatus makes every request to path answer with code and an empty body.
func (s *Server) SetStatus(path string, code int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status[path] = code
}

// WaitConnected blocks until at least one /events client is attached.
func (s *Server) WaitConnected(ctx context.Context) error {
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		s.mu.Lock()
		n := len(s.conns)
		s.mu.Unlock()
		if n > 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}

// Emit sends ev to every connected /events client.
func (s *Server) Emit(ev models.PlayerEvent) {
	s.t.Helper()
	data, err := json.Marshal(eventData(ev))
	if err != nil {
		s.t.Errorf("fakedaemon: marshal %s event: %v", ev.Type, err)
		return
	}
	env := models.EventEnvelope{Type: ev.Type, Data: data}
	s.mu.Lock()
	conns := make([]*websocket.Conn, 0, len(s.conns))
	for c := range s.conns {
		conns = append(conns, c)
	}
	s.mu.Unlock()
	for _, c := range conns {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := wsjson.Write(ctx, c, env); err != nil {
			s.t.Errorf("fakedaemon: emit %s event: %v", ev.Type, err)
		}
		cancel()
	}
}

func eventData(ev models.PlayerEvent) any {
	switch ev.Type {
	case models.EventTypeMetadata:
		return ev.Metadata
	case models.EventTypePlaying:
		return ev.Playing
	case models.EventTypePaused:
		return ev.Paused
	case models.EventTypeStopped:
		return ev.Stopped
	case models.EventTypeSeek:
		return ev.Seek
	case models.EventTypeVolume:
		return ev.Volume
	case models.EventTypeRepeatContext, models.EventTypeRepeatTrack:
		return ev.Repeat
	}
	return nil
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/events" {
		s.serveEvents(w, r)
		return
	}

	raw, _ := io.ReadAll(r.Body)
	req := Request{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Raw: raw}
	if len(raw) > 0 {
		var body map[string]any
		if json.Unmarshal(raw, &body) == nil {
			req.Body = body
		}
	}
	s.mu.Lock()
	s.reqs = append(s.reqs, req)
	code, forced := s.status[r.URL.Path]
	s.mu.Unlock()
	if forced {
		w.WriteHeader(code)
		return
	}

	switch r.URL.Path {
	case "/":
		writeJSON(w, models.HealthResponse{PlaybackReady: true})
	case "/auth/code":
		w.WriteHeader(http.StatusNoContent)
	case "/player/volume":
		if r.Method == http.MethodGet {
			writeJSON(w, models.VolumeResponse{Value: 50, Max: 100})
		}
	case "/player/play", "/player/playpause", "/player/seek", "/player/next", "/player/prev", "/player/shuffle_context":
	case "/resolver/tracks":
		q := r.URL.Query()
		offset, _ := strconv.Atoi(q.Get("offset"))
		limit, _ := strconv.Atoi(q.Get("limit"))
		s.mu.Lock()
		tracks := append([]models.ResolvedTrack{}, s.tracks...)
		s.mu.Unlock()
		writeJSON(w, models.ResolveTracksResponse{URI: q.Get("uri"), Offset: offset, Limit: limit, Total: len(tracks), Tracks: tracks})
	default:
		if !s.serveLibrary(w, r, raw) {
			http.NotFound(w, r)
		}
	}
}

func (s *Server) serveEvents(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	ctx := conn.CloseRead(context.Background())
	s.mu.Lock()
	s.conns[conn] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.conns, conn)
		s.mu.Unlock()
	}()
	select {
	case <-ctx.Done():
		conn.CloseNow()
	case <-s.done:
		conn.Close(websocket.StatusGoingAway, "fake daemon closed")
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
