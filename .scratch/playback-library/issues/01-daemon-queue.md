# 01 Daemon: queue list / remove / skip_to

Status: ready-for-agent
Repo: daemon (`../go-librespot`), branch `lazyspotify-queue` from `d54890c`
Blocked by: —

## What
Per spec "Technical decisions": add to the go-librespot fork
- `GET /player/queue?limit=20`: user-queued items then up to `limit` context items, in play order,
  each `{uri, name, artists[], provider}`. Names/artists come from the daemon's metadata fetch
  (cache per URI is fine). If a name can't be fetched, return the uri with empty name rather than fail.
- `POST /player/queue/remove {index, uri}`: remove the user-queued item at `index` (index into the
  list GET returns). 400 if index is a context item or uri mismatches.
- `POST /player/skip_to {index, uri}`: jump to item `index`; earlier queued items are dropped,
  earlier context tracks skipped. Must keep the player state machine consistent (next/prev after a
  skip_to behave normally; repeat/shuffle untouched).
- Queue lives in `p.state.player.NextTracks` (`daemon/player.go`, `setQueue`); provider field tells
  queue vs context. Hold the same locks the existing add_to_queue path holds.
- Update `api-spec.yml`, any generated code, and add tests alongside existing daemon tests.
- Optional: websocket `queue` event on change if cheap.

## Done when
- Daemon `go build ./...`, `go vet ./...`, `go test ./...` pass.
- Tests cover: list order (queued before context, limit respected), remove (ok + bad index/uri),
  skip_to dropping earlier queued items.
- In the app repo, `make daemon` builds `target/lazyspotify-librespot` from this branch.
- Commit on `lazyspotify-queue` in the daemon repo. Do not push.
