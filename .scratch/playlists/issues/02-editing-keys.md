# G02: Playlist editing keys in the app

Status: ready-for-agent
Branch: t/g02-editing-keys
Blocked by: playlists/01, settings/03, shipping/01

## What to build

Spec stories 1–22. Daemon client methods + fake-daemon handlers for the G01 endpoints (no 5xx retry). Keys `c` create (name prompt, private, pinned when in full screen), `e` rename (pre-filled), `x` remove selected song (by uri + position via existing `remove_track`), `J`/`K` move (local move first, requests sent serially, refetch on failure), `D` delete/unfollow with y/n. Works wherever a playlist's songs or the playlist list are shown; "Can't edit <name>" on non-editable; no-op on Liked Songs/albums/artists. Name prompt reported by `textInputFocused()` / `TypingActive()`. After create/rename/remove: refetch list and `cache.Invalidate` the playlist list. Logic in a new UI-free package.

## Acceptance criteria

- [ ] Each key on an editable playlist sends the expected request sequence (after `fakedaemon.Reset()`).
- [ ] Non-editable → message, no request; keys ignored while typing; `D` + `n` sends nothing.
- [ ] 409 → refetch + "Playlist changed, refreshed".
- [ ] Goldens for name prompt and confirm prompt; keys in key table and full help.
- [ ] Tests at the A0 harness / package seam named in the spec's Testing Decisions.
- [ ] `make build`, `go vet ./...`, `go test -race ./...` pass.
