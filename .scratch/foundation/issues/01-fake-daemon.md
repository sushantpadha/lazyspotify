# 01 Fake daemon

Status: ready-for-agent
Branch: t/a01-fake-daemon

## What

`internal/testkit/fakedaemon`: a fake go-librespot API server for tests.

- `New(t) *Server` starts an `httptest.Server`, closed via `t.Cleanup`.
- Answers every daemon endpoint the app calls today (see `librespot/api_client.go`):
  `/` health (playback ready), `/auth/code` (no pending code), `/player/play`,
  `/player/playpause`, `/player/seek`, `/player/next`, `/player/prev`, `/player/volume`
  (GET + POST), `/player/shuffle_context`, the resolve-tracks endpoint. Default 200 with
  sensible bodies (reuse `librespot/models` types).
- `Requests() []Request` (method, path, decoded JSON body as `map[string]any` or raw bytes),
  safe for concurrent use. `Reset()`.
- `SetStatus(path string, code int)` to force an error response on one path.
- `/events` websocket (`coder/websocket`, already a dependency): `Emit(models.PlayerEvent)`
  sends to every connected client; `WaitConnected(ctx)` blocks until a client is attached.
- `URL() string`.

Production change (minimal): an exported way to build a `*player.Player` connected to an
existing server URL with no daemon process, e.g. `librespot.Connect(serverURL)` and
`player.NewWithLibrespot(l)`. `Player.Destroy` and `WaitForDaemonFailure` must not panic
when there is no daemon. `Events()` must work (event socket started).

## Done when

- A test in `fakedaemon` connects a real `player.Player`, calls `PlayTrack` and `Next`, and
  asserts the recorded request sequence and bodies.
- A test emits a `metadata` event and receives it on `player.Events()`.
- `make build` and `go test ./...` pass.
