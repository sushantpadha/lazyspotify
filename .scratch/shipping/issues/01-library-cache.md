# E01: Disk cache for Web API library pages

Status: ready-for-agent
Branch: t/e01-library-cache
Blocked by: settings/01 (for the Clear cache row)

## What to build

Spec `.scratch/shipping/spec.md` E1, stories 1–13. New `core/cache` wraps the Web API library calls (playlists, saved tracks, saved albums, followed artists, artist albums, album tracks) with the same method shapes, stored through `core/state` under `cache/`. Stale-while-revalidate: cached page returned at once; past `cache.ttl` (default 6 h) a background refetch merges rows by URI without moving the cursor. Changed playlist `snapshot_id` drops the cached playlist-list page. `L` invalidates saved tracks. `cache.enabled` (default true). `lazyspotify cache clear` and a "Clear cache" action row in the settings menu. Expose `Invalidate(kind)` for lane G.

## Acceptance criteria

- [ ] ROADMAP done-when: second launch (`newHarnessIn`) within TTL makes 0 Web API calls (fakewebapi request count).
- [ ] Past TTL: cached page shown, exactly one background call, cursor stays on the same URI (golden).
- [ ] Changed `snapshot_id` → refetch; corrupt cache file → refetch, no error shown.
- [ ] `cache clear` CLI and the menu row both empty the cache; `cache.enabled: false` bypasses it.
- [ ] Search never cached.
- [ ] Tests at the A0 harness / package seam named in the spec's Testing Decisions.
- [ ] `make build`, `go vet ./...`, `go test -race ./...` pass.
