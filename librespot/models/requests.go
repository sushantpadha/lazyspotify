package models

import "strings"

type PlayRequest struct {
	Uri       string `json:"uri"`
	SkipToUri string `json:"skip_to_uri"`
	Paused    bool   `json:"paused"`
}

type SeekRequest struct {
	Position int  `json:"position"`
	Relative bool `json:"relative"`
}

type VolumeRequest struct {
	Volume   int  `json:"volume"`
	Relative bool `json:"relative"`
}

type ShuffleRequest struct {
	Shuffle bool `json:"shuffle_context"`
}

// IsReplayableContext reports whether contextURI is an album or playlist, the
// only contexts lazyspotify plays a track inside or remembers.
func IsReplayableContext(contextURI string) bool {
	return strings.HasPrefix(contextURI, "spotify:album:") || strings.HasPrefix(contextURI, "spotify:playlist:")
}

type RepeatContextRequest struct {
	RepeatContext bool `json:"repeat_context"`
}

type RepeatTrackRequest struct {
	RepeatTrack bool `json:"repeat_track"`
}

type AddToQueueRequest struct {
	URI string `json:"uri"`
}

// QueueItemRequest addresses one item of the GET /player/queue list; the
// daemon rejects it with 409 when URI is no longer at Index.
// It is the body of both /player/queue/remove and /player/skip_to.
type QueueItemRequest struct {
	Index int    `json:"index"`
	URI   string `json:"uri"`
}

// OutputRequest switches the audio output; an empty Device is the default one.
type OutputRequest struct {
	Device string `json:"device"`
}

type SetLikedRequest struct {
	URIs  []string `json:"uris"`
	Liked bool     `json:"liked"`
}

type PlaylistAddTracksRequest struct {
	PlaylistURI string   `json:"playlist_uri"`
	URIs        []string `json:"uris"`
}
