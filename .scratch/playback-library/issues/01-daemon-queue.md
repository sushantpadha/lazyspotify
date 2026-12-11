# 01 Daemon: queue list / remove / skip_to

Status: resolved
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

## Comments

Done on daemon branch `lazyspotify-queue`, commit `b425da1` (not pushed). Build, vet and tests
pass, both untagged and with `-tags "test_unit test_integration"`. `make daemon` builds
`target/lazyspotify-librespot`.

### Endpoint shapes
- `GET /player/queue?limit=N` (default 20, `limit=0` allowed, negative or non-numeric → 400) →
  `{"tracks":[{"uri","name","artists":[...],"provider":"queue"|"context"}]}`. All queued tracks come
  first, then up to `limit` context tracks, in play order. `tracks` and `artists` are always arrays,
  never null. If a name isn't cached the handler fetches it (up to 5 s) before it answers. If that
  fails, `name` is `""` and `artists` is `[]`. For an episode, `artists` holds the show name.
- `POST /player/queue/remove {"index","uri"}` → 200 when removed. 400 if the index is out of range, is
  a context item, or nothing is playing. 409 if the uri at that index doesn't match. 400 also for a
  missing/empty uri or a negative index.
- `POST /player/skip_to {"index","uri"}` → 200 once the track list has moved (the track then loads
  asynchronously, like `/player/next`; wait for the `metadata` event). For a queued target, the
  queued items before it are dropped. For a context target, the whole queue is dropped and the
  context items before it are skipped. Status codes are the same as for remove, plus 409 if a newer
  command superseded the jump.

### Deviations / things the app must know
- Mismatched uri → **409** (the spec allows 409/400; the ticket said 400). Treat 409 as "listing is
  stale, refetch". Out-of-range or context-item index → 400.
- The listing is the daemon's connect-state window (`NextTracks`), which holds at most **32 entries
  in total**. With a queue longer than 32, the extra queued items are not listed, and a large queue
  leaves fewer than `limit` context items. Indexes are always positions in this listing.
- Shuffle: context items are listed in shuffled play order, and `skip_to` walks the same order.
  Toggling shuffle reorders them, so an index from before the toggle gets a 409 → refetch.
- Repeat-context: the listing does not wrap past the end of the context, and skipping past the last
  listed item → 400. Repeat and shuffle are untouched by `skip_to`.
- Autoplay tracks (once the context has ended) are listed as `provider: "context"`.
- No context loaded (nothing played yet): GET returns `{"tracks":[]}`. remove/skip_to return 400.
- Queue changes made from the official Spotify apps (set_queue) can make the order differ from the
  daemon's own walk. The uri guard then returns 409 rather than act on the wrong track.
- After `skip_to`, next/prev behave as after any jump: prev goes to the previous context track
  (skipped ones included), next continues from the target.
- No websocket `queue` event (optional, skipped). Refetch after `a`, remove and skip_to.
- Side fix: the existing `/browse/{operation}` spec entry was excluded from codegen (it is routed by
  hand). Without that, regenerating `api_gen.go` broke the build.
