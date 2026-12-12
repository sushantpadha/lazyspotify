package common

import "strings"

type Entity struct {
	Name string
	Desc string
	ID   string
	Img  string
	// ContextURI/ContextName: the album/playlist a Recent row replays in.
	ContextURI  string
	ContextName string
	// DurationMs and Added ("2006-01-02") are shown as extra columns in the
	// full-screen view when known; zero/empty means unknown.
	DurationMs int
	Added      string
}

func NewEntity(name, desc, uri, img string) Entity {
	return Entity{
		Name: name,
		Desc: desc,
		ID:   uri,
		Img:  img,
	}
}

type MediaRequestKind int

const (
	GetUserPlaylists MediaRequestKind = iota
	GetSavedTracks
	GetSavedAlbums
	GetFollowedArtists
	SearchPlaylists
	SearchTracks
	SearchAlbums
	SearchArtists
	GetPlaylistTracks
	GetArtistAlbums
	GetAlbumTracks
	PlayTrack
	GetRecentTracks
	GetRecentContexts
)

type MediaRequest struct {
	Kind        MediaRequestKind
	PanelKind   ListKind
	Cursor      string
	Page        int
	EntityURI   string
	ContextURI  string
	Query       string
	ShowLoading bool
	// Accumulate marks a page fetched only to fill the filter's full list.
	Accumulate bool
	// FilterToken ties an Accumulate request to the filter run that made it.
	FilterToken uint64
	// ContextName is the display name of the playlist/album the request is
	// about (EntityURI when opening one, ContextURI when playing from one).
	ContextName string
	// Refresh marks a reload of the page on screen after a background cache
	// refetch: the list keeps the cursor on the same row.
	Refresh bool
}

type PaginationInfo struct {
	CurrentPage int
	TotalPages  int
	TotalItems  int
	HasNext     bool
	NextCursor  string
}

type ListKind int

const (
	Playlists ListKind = iota
	Albums
	Artists
	Tracks
	Shows
	Episodes
	AudioBooks
	Recent
)

type SongInfo struct {
	URI      string // the playing track
	Title    string
	Artist   string
	Album    string
	Liked    bool // in Liked Songs; shows a heart
	Position int
	Duration int
}

type VolumeInfo struct {
	Volume int
	Max    int
}

func RequestKindForListKind(kind ListKind) MediaRequestKind {
	switch kind {
	case Recent:
		return GetRecentTracks
	case Tracks:
		return GetSavedTracks
	case Albums:
		return GetSavedAlbums
	case Artists:
		return GetFollowedArtists
	default:
		return GetUserPlaylists
	}
}

func SearchRequestKindForListKind(kind ListKind) MediaRequestKind {
	switch kind {
	case Recent: // local history, not searchable
		return GetRecentTracks
	case Tracks:
		return SearchTracks
	case Albums:
		return SearchAlbums
	case Artists:
		return SearchArtists
	default:
		return SearchPlaylists
	}
}

func MediaRequestForListKind(kind ListKind) MediaRequest {
	return MediaRequest{Kind: RequestKindForListKind(kind), PanelKind: kind, Page: 1, ShowLoading: true}
}

func SearchMediaRequestForListKind(kind ListKind, query string) MediaRequest {
	query = strings.TrimSpace(query)
	return MediaRequest{Kind: SearchRequestKindForListKind(kind), PanelKind: kind, Page: 1, Query: query, ShowLoading: true}
}

func RootMediaRequestForListKind(kind ListKind, query string) MediaRequest {
	query = strings.TrimSpace(query)
	if query == "" {
		return MediaRequestForListKind(kind)
	}
	return SearchMediaRequestForListKind(kind, query)
}

func KindForRequestKind(kind MediaRequestKind) ListKind {
	switch kind {
	case GetSavedTracks, SearchTracks, GetPlaylistTracks, GetAlbumTracks:
		return Tracks
	case GetSavedAlbums, SearchAlbums, GetArtistAlbums:
		return Albums
	case GetFollowedArtists, SearchArtists:
		return Artists
	case SearchPlaylists:
		return Playlists
	case GetRecentTracks, GetRecentContexts:
		return Recent
	default:
		return Playlists
	}
}

func ListTitle(kind ListKind) string {
	switch kind {
	case Albums:
		return "Albums"
	case Artists:
		return "Artists"
	case Playlists:
		return "Playlists"
	case Tracks:
		return "Tracks"
	case Shows:
		return "Shows"
	case Episodes:
		return "Episodes"
	case AudioBooks:
		return "Audiobooks"
	case Recent:
		return "Recent"
	default:
		return "Media"
	}
}

func ListTitleAbbr(kind ListKind) string {
	switch kind {
	case Albums:
		return "AL"
	case Artists:
		return "AR"
	case Playlists:
		return "PL"
	case Tracks:
		return "TR"
	case Shows:
		return "SH"
	case Episodes:
		return "EP"
	case AudioBooks:
		return "AB"
	case Recent:
		return "RE"
	default:
		return "Media"
	}
}

func MapSlice[T any, U any](items []T, mapFn func(T) U) []U {
	mapped := make([]U, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, mapFn(item))
	}
	return mapped
}
