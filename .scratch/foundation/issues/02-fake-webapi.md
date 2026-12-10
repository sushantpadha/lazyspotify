# 02 Fake Web API

Status: ready-for-agent
Branch: t/a02-fake-webapi

## What

`internal/testkit/fakewebapi`: a fake Spotify Web API for tests, following the pattern in
`spotify/client_test.go`.

- `New(t) *Server` starts an `httptest.Server`, closed via `t.Cleanup`.
- Serves the endpoints `spotify/client.go` uses: `GET /me`, current user's playlists, saved
  tracks, saved albums, followed artists, playlist tracks, album tracks, artist albums,
  search. Small embedded JSON fixtures (`testdata/`, `//go:embed`), honouring `offset`/`limit`
  enough for pagination to work.
- `Handle(pattern string, h http.HandlerFunc)` to override one route in a test.
- `Requests()` recorder, concurrency safe.
- `Client() *spotify.SpotifyClient` returns the app's real wrapper pointed at this server.

Production change (minimal): one exported constructor in `spotify/` that wraps a prebuilt
`*spotifyapi.Client`, e.g. `spotify.NewFromAPIClient(c)`. No interface.

## Done when

- A test fetches the first page of user playlists and the second page of saved tracks through
  `Client()` and gets the fixture data.
- `make build` and `go test ./...` pass.
