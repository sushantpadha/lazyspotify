# Foundation (lane A)

Status: ready-for-agent

Plumbing every later lane builds on. No user-visible change.

## Goals

1. **A0 test harness.** A test can boot `app.Model` against a fake daemon and a fake Spotify
   Web API, push player events, send keys, and compare the rendered view to a golden file.
2. **A1 `core/state`.** One small API for every file the app persists locally.

## Decisions

- **No `spotify.Client` interface.** The backlog asked for one. The repo already fakes the Web
  API by pointing the real `zmb3/spotify` client at an `httptest.Server` with
  `spotifyapi.WithBaseURL` (`spotify/client_test.go`). The harness reuses that: a fake HTTP
  server with JSON fixture pages, plus one exported constructor that wraps a prebuilt
  `*spotifyapi.Client`. Less code, and it exercises the real request/response mapping.
- **No daemon in tests.** `librespot.Librespot` and `player.Player` get exported constructors
  that connect to an already-running server URL (API client + event socket) without starting
  a daemon process. `Destroy` must tolerate a nil daemon.
- **App-level harness lives in `ui/v1/app` test files** (package `app`), so it can set
  unexported fields instead of adding production hooks to the hot file `model.go`. Shared
  fakes live under `internal/testkit/` so other packages can use them.
- **Goldens are plain text.** ANSI is stripped (`charmbracelet/x/ansi`, already a dependency)
  before comparison; files under `testdata/*.golden`, regenerated with `go test ./... -update`.
- **State dir:** `$XDG_STATE_HOME/lazyspotify`, fallback `~/.local/state/lazyspotify`; on macOS
  `~/Library/Application Support/lazyspotify/state`. Tests override it with an env var
  `LAZYSPOTIFY_STATE_DIR` (also handy for users).

## Packages

| Path | Contents |
|---|---|
| `internal/testkit/fakedaemon` | `httptest.Server` for the daemon endpoints the app calls, request recorder, controllable `/events` websocket |
| `internal/testkit/fakewebapi` | `httptest.Server` serving Web API fixture pages, request recorder |
| `core/state` | `Load[T]`, `Save[T]`, `Dir()` |
| `ui/v1/app/harness_test.go` | boots `Model` on the two fakes, golden helper |

## Out of scope

Converting existing tests to the harness. Fixtures beyond what the tickets' own tests need.

## Tickets

| # | Ticket | Blocked by |
|---|---|---|
| 01 | fake daemon + daemon-less player constructor | — |
| 02 | fake Web API + client constructor | — |
| 03 | app harness, golden snapshots, end-to-end smoke test | 01, 02 |
| 04 | `core/state` | — |
