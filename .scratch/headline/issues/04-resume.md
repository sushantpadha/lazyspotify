# 04 Resume last session

Status: ready-for-agent
Branch: t/b04-resume
Blocked by: 01, 03

## What
- `core/session`: `Snapshot{URI, ContextURI string, PositionMs int, Shuffled bool}`, saved via
  `core/state` (`session.json`). A small saver with injected clock: save every 15 s while playing
  (driven by the app tick), and on clean quit.
- On startup after `playerReady`, if `session.resume` and a snapshot exists: send the request
  sequence from the spec. Any error → log, clear nothing visible, carry on. Never send playpause/resume.
- The resumed, paused track must not be counted as a play by history until it actually plays.

## Done when (harness tests)
- With a saved snapshot: exact daemon request sequence asserted (play paused with skip_to, seek,
  shuffle), and no `/player/playpause` request.
- `session.resume=false` → no requests.
- `/player/play` returns 500 → no further resume requests, no error on screen (golden or contains-check).
- Playing for 15 s of fake time writes a snapshot with the current position; quit writes one too.
- `make build`, `go vet ./...`, `go test -race ./...` pass.
