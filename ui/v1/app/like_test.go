package app

import (
	"strings"
	"testing"
)

func likeReqs(h *harness) (gets, posts int) {
	for _, r := range h.daemon.Requests() {
		if r.Path == "/library/liked" {
			if r.Method == "GET" {
				gets++
			} else {
				posts++
			}
		}
	}
	return
}

func TestLikeToggleShowsHeartAndNotice(t *testing.T) {
	h := newHarness(t, 120, 40)
	clk := useFakeClock(t, h)
	h.Emit(testSongEvent())
	h.daemon.Reset()

	h.Key("L")
	if !h.daemon.IsLiked("spotify:track:test") {
		t.Fatal("daemon not updated")
	}
	if v := h.View(); !strings.Contains(v, "Liked Test Song") {
		t.Fatalf("no notice:\n%s", v)
	}
	h.listen(clk, noticeDuration)
	v := h.View()
	if !strings.Contains(v, "Test Song ♥") {
		t.Fatalf("no heart:\n%s", v)
	}
	assertGolden(t, "liked_120x40", v)

	h.Key("L")
	if h.daemon.IsLiked("spotify:track:test") {
		t.Fatal("still liked")
	}
	if v := h.View(); !strings.Contains(v, "Removed Test Song from Liked Songs") {
		t.Fatalf("no notice:\n%s", v)
	}
	h.listen(clk, noticeDuration)
	if v := h.View(); strings.Contains(v, "♥") {
		t.Fatalf("heart stayed:\n%s", v)
	}
}

func TestLikeFailureRollsBack(t *testing.T) {
	h := newHarness(t, 120, 40)
	clk := useFakeClock(t, h)
	h.Emit(testSongEvent())
	h.daemon.SetStatus("/library/liked", 500)
	// the POST fails; the earlier GET of the metadata fetch is not forced here
	h.Key("L")
	if v := h.View(); !strings.Contains(v, "Couldn't update Liked Songs") {
		t.Fatalf("no error notice:\n%s", v)
	}
	h.listen(clk, noticeDuration)
	if v := h.View(); strings.Contains(v, "♥") {
		t.Fatalf("heart not rolled back:\n%s", v)
	}
	if h.m.songInfo.Liked {
		t.Fatal("songInfo still liked")
	}
}

func TestLikeShowsHeartForAlreadyLikedTrack(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.daemon.SetLiked("spotify:track:test")
	h.Emit(testSongEvent())
	if v := h.View(); !strings.Contains(v, "Test Song ♥") {
		t.Fatalf("no heart:\n%s", v)
	}
}

func TestLikeOnAlbumRowNeedsTrack(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("tab")
	h.Key("tab") // albums
	h.daemon.Reset()
	h.Key("L")
	if v := h.View(); !strings.Contains(v, "Select a track to like") {
		t.Fatalf("no notice:\n%s", v)
	}
	if _, posts := likeReqs(h); posts != 0 {
		t.Fatal("request sent for an album")
	}
}

func TestLikeFetchIsCachedPerURI(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	if gets, _ := likeReqs(h); gets != 1 {
		t.Fatalf("first metadata gets = %d", gets)
	}
	h.Emit(testSongEvent())
	if gets, _ := likeReqs(h); gets != 1 {
		t.Fatalf("second metadata fetched again: %d", gets)
	}
}

func TestLikeIgnoresStaleFetch(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Emit(trackMeta("spotify:track:other", "Other", ""))
	h.Send(likedFetchMsg{uri: "spotify:track:test", liked: true})
	if h.m.songInfo.Liked || strings.Contains(h.View(), "♥") {
		t.Fatal("stale fetch applied to the current track")
	}
}

func TestLikeOnPanelTrackRow(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("tab") // tracks
	h.Key("L")
	if !h.daemon.IsLiked("spotify:track:saved01") {
		t.Fatal("row track not liked")
	}
	if v := h.View(); !strings.Contains(v, "Liked Track 01") {
		t.Fatalf("no notice:\n%s", v)
	}
}
