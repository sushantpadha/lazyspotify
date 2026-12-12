# Roadmap: lane flow and feature backlog

The meta workflow across lanes. Ground rules and key allocation live in `CLAUDE.md`.
The backlog below is source material: each lane's section is pasted into that lane's grilling,
then superseded by the lane's spec and tickets in `.scratch/<lane-slug>/`.

## Per-lane flow

Roles: the **user** decides features and UX only. The **orchestrator** (main Opus session)
owns everything technical: reading the code, specs, tickets, ADRs, glossary, delegation,
merging and review. Codebase questions never go to the user.

1. **Grill** (user + orchestrator): `/grilling`, opened with the lane's backlog section.
   Feature and behaviour questions only: what it does, keys, edge cases the user would notice,
   what's in or out. The orchestrator answers anything technical itself from the code.
   `/prototype` only when the user needs to see a UI to decide. Lane A skips this step:
   it is pure plumbing, so the orchestrator specs it directly.
2. **Spec + tickets** (orchestrator): write `.scratch/<lane-slug>/spec.md` and
   `issues/NN-<slug>.md` per `docs/agents/issue-tracker.md`, with `Blocked by:` lines.
   Terms go in `GLOSSARY.md`, hard-to-reverse choices in `docs/adr/` (`/domain-modeling`).
   User skims the spec and says go.
3. **Build** (orchestrator + subagents, no user): branch `lane/<lane-slug>` from `main`.
   One subagent per ticket in its own worktree off the lane branch (see `CLAUDE.md`), branch `t/<lane><NN>-<slug>`, working
   test-first (`/tdd`). Unblocked tickets run in parallel, chains run in order. Each ticket
   is done when `make build` and `go test ./...` pass in its worktree. The orchestrator
   merges each ticket into the lane branch and re-runs the tests.
4. **Review** (orchestrator): `/code-review` on `main...lane/<lane-slug>`, fix findings via
   subagents, then hand the user a short "try this" list to check the features by hand.
5. **Land + retro**: user OKs, lane branch merges to `main`. Orchestrator writes lessons
   into `CLAUDE.md`, sets the lane to `done` and deletes its backlog section.

Planning of the next lane may overlap with building the current one; building waits on Foundation.

## Lane status

Phases: `backlog` → `grilled` → `specced` → `ticketed` → `building` → `done`.

| Lane | Slug | Phase | Notes |
|---|---|---|---|
| A Foundation | `foundation` | done | Harness + core/state. |
| B Headline | `headline` | done | Recent panel, resume, visualizer. |
| C Playback & library | `playback-library` | done | Hand-tested 2026-12-11. Daemon pin bump moved to E3. |
| D UX | `ux` | done | Hand-tested 2026-12-11. D06 reviewed + fixed (session 4). |
| F Settings menu + full-screen view | `settings` | **done** (merged to main, reviewed) | Grilled 2026-12-11. Spec `.scratch/settings/spec.md`. |
| G Playlist editing | `playlists` | building (G01 daemon done; G02 waits on live check) | Grilled 2026-12-11. Daemon first. Spec `.scratch/playlists/spec.md`. |
| E Robustness & shipping | `shipping` | E1/E2 **done** (merged, reviewed); E3 release left | Grilled 2026-12-11. E3 last. Spec `.scratch/shipping/spec.md`. |

---

# Backlog

Upstream issue numbers are noted where a feature closes one. Sizes: `XS`–`L`.

## Dependency graph / lanes

Lanes A-D are done. Remaining:

```
F settings menu + full-screen view ──> G playlist editing (daemon first)
E1 cache ─┐
E2 doctor ┴─ independent of each other and of F/G
E3 packaging + CI + daemon pin ── last: packages whatever landed (F, G, E1, E2)
```

F and E1/E2 touch different code (F: config + a new overlay; E1: spotify client paging; E2: a new
subcommand + fatal screen) and can be built in parallel once each is grilled and specced.

---

## E — Robustness & shipping

### E1. Local cache for library pages  `M–L`  (closes upstream #16)
- Cache Web API pages (playlists, saved albums/tracks, followed artists, playlist tracks)
  on disk via A1 under `cache/`. Stale-while-revalidate: render the cache instantly, refresh
  in the background, and diff into the list without moving the cursor.
- Invalidate playlist tracks by `snapshot_id`. Configurable TTL (default 6 h). Config
  `cache.enabled`, and `lazyspotify cache clear`.
- **Done when:** the second launch in a test makes 0 Web API calls within the TTL, and a
  changed `snapshot_id` triggers a refetch.

### E2. `lazyspotify doctor` + better daemon failure screen  `M`  (helps upstream #60)
- `doctor` subcommand checks: client ID set, token store readable, daemon binary resolves
  and `--version` runs, port 4040 free, audio backend reachable, `cava` present, keyring
  Secret Service on D-Bus. Prints ✓/✗ with a fix hint for each.
- When the daemon dies, the fatal screen shows the last 20 lines of daemon stderr and
  suggests running `lazyspotify doctor`.

### E3. Fork packaging + CI  `S`
- GitHub Actions on `ubuntu-24.04`: build app + daemon, run tests, produce a `.deb`.
  Package name `lazyspotify` with a `+fork.N` version suffix. `Recommends: cava`.
- Smoke test: install the `.deb` in an `ubuntu:26.04` container and run `lazyspotify --version`
  and `lazyspotify doctor --no-network`.
- Release on tag. Keep this repo's `debian/` as the base.
- **Daemon pin**: `packaging/release-manifest.yaml` pins go-librespot `d54890c`, which lacks the
  queue endpoints (branch `lazyspotify-queue`, tip `f2d2c0a`, unpushed in `../go-librespot`).
  The daemon branch must be pushed somewhere the release build can fetch (user's call: which
  remote) and the pin bumped, or packaged builds ship without a working queue.

---

## F — Settings menu

User request (2026-12-11): an in-app settings menu instead of more hotkeys.
- Toggles/choices for: theme (default/gruvbox/mono), lyrics on/off, visualizer on/off, cassette
  style (needs the alternate art skipped in D6), width of the text/media panel, and other existing
  config keys where it makes sense.
- Lyrics entry must say next to it that it sends track/artist/album/duration to lrclib.net.
- Folded-in follow-ups from lanes C/D: alternate "minimal" cassette art (skipped in D6); theming
  bubbles' help bar and list chrome in the default theme; queue overlay marking a queued copy of a
  track that is also in the playing context (looked like a bug in the playtest).
- Open questions for the grill: how it opens (key? `?`-style overlay?), live apply vs restart,
  writes back to `config.yml` or to `core/state`, whether `v`/`y` hotkeys stay, which config keys
  are exposed, reset-to-default.

## Out of scope (for now)
Local files / other providers (upstream #14), proxy support (#40), macOS-specific issues
(#50), NixOS packaging (#61). Each is either large or not relevant to Ubuntu users.
