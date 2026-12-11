// Package library holds session-local Spotify library state.
package library

// Likes caches whether tracks are in Liked Songs, per URI, for the session.
type Likes struct{ m map[string]bool }

// Get returns the cached state and whether it is known.
func (l *Likes) Get(uri string) (liked, known bool) {
	liked, known = l.m[uri]
	return
}

func (l *Likes) Set(uri string, liked bool) {
	if l.m == nil {
		l.m = map[string]bool{}
	}
	l.m[uri] = liked
}
