# Handoff: orchestrating the remaining lanes

Read this first in a fresh session, then `CLAUDE.md`, `.scratch/ROADMAP.md` and `.scratch/DECISIONS.md`.

## Your role

You are the orchestrator. The user decides **features and UX only** and does not want to be
involved in analysing the app. You own everything technical: reading code, specs, tickets,
delegation to subagents, merging, review, fixes. Never ask the user a codebase question; look it up.
Per-lane flow: `.scratch/ROADMAP.md` ("Per-lane flow"). Ticket worktree recipe and lessons: `CLAUDE.md`.

## State (2026-12-11, session 5)

| Lane | State |
|---|---|
| A Foundation, B Headline | done |
| C Playback & library | **done**, hand-tested by the user |
| D UX (incl. D6 themes) | **done**, hand-tested by the user |
| F Settings menu + full-screen view | **specced** (`.scratch/settings/spec.md`) |
| G Playlist editing | **specced** (`.scratch/playlists/spec.md`), blocked by F |
| E Robustness & shipping | **specced** (`.scratch/shipping/spec.md`) |

- `main` == `origin/main` (pushed, user OK). Working tree clean. No ticket worktrees left.
- Daemon: `../go-librespot` branch `lazyspotify-queue` (tip `f2d2c0a`) holds the queue endpoints and
  all review fixes, plus the 1024-entry queue listing. Pushed to the user's fork
  `sushantpadha/go-librespot` (remote `fork`). `make daemon` builds it locally. See "User decisions pending".
- Specs/tickets of finished lanes stay in `.scratch/<lane>/` for reference; all tickets `resolved`.

## Pending work (2026-12-12 overnight run)

- Done: settings/01–03 + review fixes, shipping/01–03 + review fixes, both lanes merged into `main`
  (`6a0c146`, `156ebbb`), pushed. playlists/01 (daemon) done earlier.
- User-facing notes and veto list: `.scratch/REVIEW-FOR-USER.md`. Raise it first.

Next:
1. **Live playlist check (needs the user running `make run`)**: via daemon :4040 create
   `lazyspotify-test`, rename, remove. Must pass before playlists/02.
2. playlists/02: worktree off `main` (has full screen + `cache.Invalidate`), branch `t/g02-editing-keys`,
   merge into `lane/playlists`; then review.
3. shipping/04 fork release last (daemon tag after G merges).

## User decisions pending

- None blocking. Push only to the user's own forks/clones, never upstream.
- Lane branches `lane/playback-library`, `lane/ux`, `cloud/finish-lanes-c-d` are merged; keep until
  the user says to clean up.

## Known gaps carried forward

- Resume: if the paused load fails, the pending seek stays until the next metadata event (`ponytail:` comment in `core/session`).
- Daemon can take ~30 s to connect when a Spotify access point times out. E2 candidate (startup feedback).
- `v` (visualizer) and `y` (lyrics) only work with the media panel closed.
- `/player/output` with nothing playing records the device without probing it (daemon `ponytail:` comment).
- Mono theme shows errors in the same white as titles; theme colour overrides can't come from env vars.

## Dev setup (already done on this machine)

`make daemon` (needs `libasound2-dev libogg-dev libvorbis-dev libflac-dev libmpg123-dev`), then
`make run`. `make build` compiles in the local daemon path when `target/lazyspotify-librespot` exists.
Logs: `~/.config/lazyspotify/lazyspotify.log`, `daemon.log`.
Architecture explainer for the user: https://claude.ai/artifact/8N8hjJMZWVuuE1bXmQgrMf

## Opening prompt for the next session

> Read `.scratch/HANDOFF.md`, `CLAUDE.md`, `.scratch/ROADMAP.md` and `.scratch/DECISIONS.md`.
> Continue as orchestrator: build the ticket waves listed under "Pending work".
