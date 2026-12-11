package librespot

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/internal/testkit/fakedaemon"
	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

func newFakeClient(t *testing.T) (*LibrespotApiClient, *fakedaemon.Server) {
	t.Helper()
	d := fakedaemon.New(t)
	return NewLibrespotApiClient(&LibrespotApiServer{url: d.URL()}), d
}

// onlyRequest returns the single request the daemon saw, after checking its method and path.
func onlyRequest(t *testing.T, d *fakedaemon.Server, method, path string) fakedaemon.Request {
	t.Helper()
	reqs := d.Requests()
	if len(reqs) != 1 || reqs[0].Method != method || reqs[0].Path != path {
		t.Fatalf("requests = %+v, want one %s %s", reqs, method, path)
	}
	return reqs[0]
}

func TestGetStatusDecodesRepeatAndShuffle(t *testing.T) {
	c, d := newFakeClient(t)
	d.SetPlayerStatus(models.Status{RepeatContext: true, RepeatTrack: true, ShuffleContext: true, Paused: true})

	got, err := c.GetStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !got.RepeatContext || !got.RepeatTrack || !got.ShuffleContext || !got.Paused {
		t.Fatalf("status = %+v", got)
	}
	onlyRequest(t, d, "GET", "/status")
}

func TestGetStatusErrors(t *testing.T) {
	c, d := newFakeClient(t)
	d.SetStatus("/status", http.StatusNoContent)
	if _, err := c.GetStatus(context.Background()); !errors.Is(err, ErrNoSession) {
		t.Fatalf("204: err = %v, want ErrNoSession", err)
	}
	d.SetStatus("/status", http.StatusBadRequest)
	if _, err := c.GetStatus(context.Background()); err == nil {
		t.Fatal("400: err = nil")
	}
}

func TestRepeatPostsBodiesAndUpdatesStatus(t *testing.T) {
	c, d := newFakeClient(t)
	ctx := context.Background()
	if code := c.SetRepeatContext(ctx, true); code != http.StatusOK {
		t.Fatalf("SetRepeatContext = %d", code)
	}
	if got := onlyRequest(t, d, "POST", "/player/repeat_context").Body; !reflect.DeepEqual(got, map[string]any{"repeat_context": true}) {
		t.Fatalf("body = %v", got)
	}
	d.Reset()
	c.SetRepeatTrack(ctx, true)
	if got := onlyRequest(t, d, "POST", "/player/repeat_track").Body; !reflect.DeepEqual(got, map[string]any{"repeat_track": true}) {
		t.Fatalf("body = %v", got)
	}
	if st := d.PlayerStatus(); !st.RepeatContext || !st.RepeatTrack {
		t.Fatalf("fake status = %+v", st)
	}
	c.SetRepeatContext(ctx, false)
	c.SetRepeatTrack(ctx, false)
	if st := d.PlayerStatus(); st.RepeatContext || st.RepeatTrack {
		t.Fatalf("fake status = %+v, want repeat off", st)
	}
}

func TestQueueClient(t *testing.T) {
	c, d := newFakeClient(t)
	ctx := context.Background()
	d.SetQueue([]models.QueueTrack{
		{URI: "spotify:track:c1", Name: "C1", Artists: []string{"A"}, Provider: models.QueueProviderContext},
		{URI: "spotify:track:c2", Name: "C2", Provider: models.QueueProviderContext},
	})

	if code := c.AddToQueue(ctx, "spotify:track:q1"); code != http.StatusOK {
		t.Fatalf("AddToQueue = %d", code)
	}
	if got := d.Requests()[0].Body; !reflect.DeepEqual(got, map[string]any{"uri": "spotify:track:q1"}) {
		t.Fatalf("add body = %v", got)
	}
	c.AddToQueue(ctx, "spotify:track:q2")

	d.Reset()
	got, err := c.GetQueue(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if r := onlyRequest(t, d, "GET", "/player/queue"); r.Query.Get("limit") != "1" {
		t.Fatalf("limit = %q", r.Query.Get("limit"))
	}
	var uris []string
	for _, tr := range got.Tracks {
		uris = append(uris, tr.URI)
	}
	// user-queued items first, in order, then only `limit` context items
	if want := []string{"spotify:track:q1", "spotify:track:q2", "spotify:track:c1"}; !reflect.DeepEqual(uris, want) {
		t.Fatalf("queue = %v, want %v", uris, want)
	}
	if got.Tracks[2].Provider != "context" || got.Tracks[2].Artists[0] != "A" || got.Tracks[2].Name != "C1" {
		t.Fatalf("context row = %+v", got.Tracks[2])
	}

	d.Reset()
	if code := c.RemoveFromQueue(ctx, 0, "spotify:track:q1"); code != http.StatusOK {
		t.Fatalf("RemoveFromQueue = %d", code)
	}
	if b := onlyRequest(t, d, "POST", "/player/queue/remove").Body; !reflect.DeepEqual(b, map[string]any{"index": float64(0), "uri": "spotify:track:q1"}) {
		t.Fatalf("remove body = %v", b)
	}
	// a mismatching uri, or a context item, is refused
	if code := c.RemoveFromQueue(ctx, 0, "spotify:track:nope"); code != http.StatusConflict {
		t.Fatalf("remove mismatch = %d, want 409", code)
	}
	if code := c.RemoveFromQueue(ctx, 1, "spotify:track:c1"); code != http.StatusConflict {
		t.Fatalf("remove context item = %d, want 409", code)
	}

	d.Reset()
	if code := c.SkipTo(ctx, 1, "spotify:track:c1"); code != http.StatusOK {
		t.Fatalf("SkipTo = %d", code)
	}
	if b := onlyRequest(t, d, "POST", "/player/skip_to").Body; !reflect.DeepEqual(b, map[string]any{"index": float64(1), "uri": "spotify:track:c1"}) {
		t.Fatalf("skip body = %v", b)
	}
	if q := d.Queue(); len(q) != 1 || q[0].URI != "spotify:track:c2" {
		t.Fatalf("queue after skip = %+v", q)
	}
}

func TestSetOutputPostsDevice(t *testing.T) {
	c, d := newFakeClient(t)
	c.SetOutput(context.Background(), "alsa_output.usb")
	if b := onlyRequest(t, d, "POST", "/player/output").Body; !reflect.DeepEqual(b, map[string]any{"device": "alsa_output.usb"}) {
		t.Fatalf("body = %v", b)
	}
	if d.Output() != "alsa_output.usb" {
		t.Fatalf("output = %q", d.Output())
	}
	d.Reset()
	c.SetOutput(context.Background(), "")
	if b := d.Requests()[0].Body; !reflect.DeepEqual(b, map[string]any{"device": ""}) {
		t.Fatalf("default-device body = %v, want an explicit empty device", b)
	}
}

func TestLikedClient(t *testing.T) {
	c, d := newFakeClient(t)
	ctx := context.Background()
	d.SetLiked("spotify:track:a")

	got, err := c.GetLiked(ctx, []string{"spotify:track:a", "spotify:track:b"})
	if err != nil {
		t.Fatal(err)
	}
	if r := onlyRequest(t, d, "GET", "/library/liked"); r.Query.Get("uris") != "spotify:track:a,spotify:track:b" {
		t.Fatalf("uris = %q", r.Query.Get("uris"))
	}
	want := []models.LikedState{{URI: "spotify:track:a", Liked: true}, {URI: "spotify:track:b"}}
	if !reflect.DeepEqual(got.Items, want) {
		t.Fatalf("items = %+v", got.Items)
	}

	d.Reset()
	if code := c.SetLiked(ctx, []string{"spotify:track:b"}, true); code != http.StatusOK {
		t.Fatalf("SetLiked = %d", code)
	}
	if b := onlyRequest(t, d, "POST", "/library/liked").Body; !reflect.DeepEqual(b, map[string]any{"uris": []any{"spotify:track:b"}, "liked": true}) {
		t.Fatalf("body = %v", b)
	}
	if !d.IsLiked("spotify:track:b") {
		t.Fatal("fake daemon did not save the like")
	}
	c.SetLiked(ctx, []string{"spotify:track:a"}, false)
	if d.IsLiked("spotify:track:a") {
		t.Fatal("fake daemon did not remove the like")
	}
}

func TestGetLikedValidatesURICount(t *testing.T) {
	c, d := newFakeClient(t)
	if _, err := c.GetLiked(context.Background(), nil); err == nil {
		t.Fatal("no uris: err = nil")
	}
	if _, err := c.GetLiked(context.Background(), make([]string, 51)); err == nil {
		t.Fatal("51 uris: err = nil")
	}
	if len(d.Requests()) != 0 {
		t.Fatalf("invalid calls reached the daemon: %+v", d.Requests())
	}
}

func TestPlaylistsClient(t *testing.T) {
	c, d := newFakeClient(t)
	ctx := context.Background()
	d.SetPlaylists([]models.LibraryPlaylist{
		{URI: "spotify:playlist:1", Name: "One", CanEdit: true},
		{URI: "spotify:playlist:2", Name: "Two", Collaborative: true, CanEdit: true},
		{URI: "spotify:playlist:3", Name: "Three"},
	})
	d.SetPlaylistTracks("spotify:playlist:1", "spotify:track:a")

	got, err := c.GetPlaylists(ctx, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if r := onlyRequest(t, d, "GET", "/library/playlists"); r.Query.Get("offset") != "1" || r.Query.Get("limit") != "2" {
		t.Fatalf("query = %v", r.Query)
	}
	if got.Total != 3 || len(got.Items) != 2 || got.Items[0].Name != "Two" || !got.Items[0].Collaborative || !got.Items[0].CanEdit {
		t.Fatalf("page = %+v", got)
	}

	d.Reset()
	contains, err := c.PlaylistContains(ctx, "spotify:playlist:1", []string{"spotify:track:a", "spotify:track:b"})
	if err != nil {
		t.Fatal(err)
	}
	r := onlyRequest(t, d, "GET", "/library/playlists/contains")
	if r.Query.Get("playlist_uri") != "spotify:playlist:1" || r.Query.Get("uris") != "spotify:track:a,spotify:track:b" {
		t.Fatalf("query = %v", r.Query)
	}
	want := []models.PlaylistContainsState{{URI: "spotify:track:a", Contained: true}, {URI: "spotify:track:b"}}
	if !reflect.DeepEqual(contains.Items, want) {
		t.Fatalf("contains = %+v", contains.Items)
	}

	d.Reset()
	if code := c.PlaylistAddTracks(ctx, "spotify:playlist:1", []string{"spotify:track:b"}); code != http.StatusOK {
		t.Fatalf("PlaylistAddTracks = %d", code)
	}
	b := onlyRequest(t, d, "POST", "/library/playlists/add_tracks").Body
	if !reflect.DeepEqual(b, map[string]any{"playlist_uri": "spotify:playlist:1", "uris": []any{"spotify:track:b"}}) {
		t.Fatalf("body = %v", b)
	}
	if got := d.PlaylistTracks("spotify:playlist:1"); !reflect.DeepEqual(got, []string{"spotify:track:a", "spotify:track:b"}) {
		t.Fatalf("playlist tracks = %v", got)
	}
}

func TestLaneCPostsAreNotRetriedOn5xx(t *testing.T) {
	c, d := newFakeClient(t)
	d.SetStatus("/player/output", http.StatusInternalServerError)
	if code := c.SetOutput(context.Background(), "sink.a"); code != http.StatusInternalServerError {
		t.Fatalf("SetOutput = %d, want 500", code)
	}
	onlyRequest(t, d, "POST", "/player/output")

	// the existing transport calls keep retrying 5xx
	d.Reset()
	d.SetStatus("/player/next", http.StatusInternalServerError)
	c.Next(context.Background())
	if n := len(d.Requests()); n < 2 {
		t.Fatalf("Next sent %d requests, want retries", n)
	}
}
