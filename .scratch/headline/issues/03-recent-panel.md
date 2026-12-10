# 03 Recent panel + wiring

Status: ready-for-agent
Branch: t/b03-recent-panel
Blocked by: 01, 02

## What
- New list kind / panel **Recent** as the 5th panel (reachable with `tab` like the others).
  Rows per spec. `R` flips Tracks ⇄ Contexts while Recent has focus. Live updates when a play is
  recorded.
- Wire `core/history.Tracker` into the app: feed player events and the existing tick; call
  `SetContextName` when playback starts from a playlist/album row in the UI.
- `enter` on a track: `PlayTrack(uri, contextURI)` (existing path; empty context plays alone).
  `enter` on a context: play the context with skip-to its last track.
- Keep hot files to wiring; logic in the history package and a Recent component.

## Done when (harness tests, `ui/v1/app`)
- Fake-daemon test: play 3 tracks (one skipped under 30 s) with a fake clock → Recent shows 2 in the
  right order; rebuilding the harness (restart, same state dir) still shows them.
- `R` switches to Contexts and shows the playlist's stashed name.
- `enter` on a track and on a context sends the expected `/player/play` bodies.
- Golden snapshots of the Recent panel (both views) at 120x40.
- `make build`, `go vet ./...`, `go test -race ./...` pass.
