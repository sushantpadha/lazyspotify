# 03 Repeat `r`

Status: ready-for-agent
Branch: t/c03-repeat
Blocked by: 02

## What
Spec "C2 Repeat". `r` (panel closed) cycles off → context → track → off by calling
`/player/repeat_context` and `/player/repeat_track` with the needed booleans (going to "one" sets
track true; going to "off" clears both). Initial state from `GET /status` after player ready.
Indicator `⟳` / `⟳1` beside the shuffle indicator in the player view. Update from websocket
events if the daemon sends `repeat_context`/`repeat_track` events (check `librespot/models`).
Logic outside hot files (e.g. small type in `core/player` or `ui/v1/player`).

## Done when
- Harness test: 3 presses → exact request sequence/bodies; status-driven initial state.
- Golden snapshot with `⟳1` shown.
- `make build`, `go vet ./...`, `go test -race ./...` pass.
