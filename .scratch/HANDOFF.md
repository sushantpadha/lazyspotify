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

## Pending work (paused 2026-12-12 by the user)

Build status (subagents run on **sonnet**, see memory):
- Done + merged: settings/01, settings/02 → `lane/settings`; shipping/01, 02, 03 → `lane/shipping`
  (lane/shipping also contains F01: land lane/settings first); playlists/01 → daemon
  `lazyspotify-queue` `e11f7d9`, pushed to `fork`.
- **settings/03 interrupted**: worktree `.claude/worktrees/f03-full-screen`, branch `t/f03-full-screen`,
  tip is a `wip(f03)` commit of partial work (3 files). Resume: new sonnet agent on that worktree
  with the same ticket, told to continue from the WIP (squash it in its final commit).
- Lane worktrees `.claude/worktrees/lane-settings` / `lane-shipping` are checked out for merging.

Next:
1. Finish settings/03, merge into lane/settings.
2. **Live playlist check (needs the user):** user runs the app (`make run`), then via the daemon on
   :4040 create `lazyspotify-test`, rename it, remove it. Must pass before playlists/02.
3. playlists/02 (blocked by settings/03 + live check), worktree off lane/playlists with lane/settings
   and lane/shipping merged in (needs full screen + `cache.Invalidate`).
4. Lane reviews (`/code-review` medium) for settings, shipping, playlists; known review items in
   DECISIONS "Session 5 build notes" (crash view clips < 26 rows; open filter keeps old theme).
5. shipping/04 fork release last.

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
