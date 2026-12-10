# 02 core/history

Status: ready-for-agent
Branch: t/b02-history-core

## What
New package `core/history` (no UI). See spec "B1" and "Technical decisions".
- `Entry{URI, Name, Artists []string, Album, ContextURI, ContextName string, PlayedAt time.Time}`.
- `Tracker` with injected `now func() time.Time`: `OnEvent(models.PlayerEvent)`, `Tick()`, and
  `SetContextName(contextURI, name)`. Records an entry when the current track has accumulated
  30 s or 50% of duration of actual playing time. Only album/playlist contexts are kept.
  Context name: stash > album name (album contexts) > `Playlist`.
- Store via `core/state` (`history.json`), newest first, capped at `max` entries, loaded once.
  `enabled=false` → never records.
- Queries: `Tracks()` (deduped by URI, most recent first), `Contexts()` (deduped by context URI,
  each with the last track URI played in it and its time).
- A change notification the UI can use (e.g. `Record` returns the new entry / a bool), no goroutines.
- `RelativeTime(t, now) string` per the spec's format.

## Done when
- Table tests over event sequences with a fake clock: play 3 tracks, one skipped at 20 s → 2 recorded;
  short track (40 s) counts at 20 s; pause time doesn't count; seek forward doesn't count as listened;
  same track replayed later moves to top of `Tracks()` but both plays stay in the log.
- Contexts: album + playlist (named via stash) + search track (no context) → 2 contexts, right names,
  right last track.
- Cap and restart: 501 records → 500 on reload. `enabled=false` → nothing saved.
- `RelativeTime` table test across all buckets.
- `make build`, `go vet ./...`, `go test -race ./...` pass.
