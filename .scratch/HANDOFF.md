# Handoff: orchestrating the remaining lanes

Read this first in a fresh session, then `CLAUDE.md`, `.scratch/ROADMAP.md` and `.scratch/DECISIONS.md`.

## Your role

You are the orchestrator. The user decides **features and UX only** and does not want to be
involved in analysing the app. You own everything technical: reading code, specs, tickets,
delegation to subagents, merging, review, fixes. Never ask the user a codebase question; look it up.
Per-lane flow: `.scratch/ROADMAP.md` ("Per-lane flow"). Ticket worktree recipe and lessons: `CLAUDE.md`.

## State (2026-12-11, end of session 4)

| Lane | State |
|---|---|
| A Foundation, B Headline | done |
| C Playback & library | **done**, hand-tested by the user |
| D UX (incl. D6 themes) | **done**, hand-tested by the user |
| F Settings menu | backlog, **needs grilling** |
| E Robustness & shipping | backlog, **needs grilling** |

- `main` == `origin/main` (pushed, user OK). Working tree clean. No ticket worktrees left.
- Daemon: `../go-librespot` branch `lazyspotify-queue` (tip `3ba8478`) holds the queue endpoints and
  all review fixes. **Unpushed**; `make daemon` builds it locally. See "User decisions pending".
- Specs/tickets of finished lanes stay in `.scratch/<lane>/` for reference; all tickets `resolved`.

## Pending work

Nothing is fully specced, so nothing can start building yet. In order:

1. **Grill lane F (settings menu)** with `/grilling`, using ROADMAP section "F". Open questions are
   listed there (how it opens, live apply vs restart, config.yml vs core/state, fate of `v`/`y`,
   which keys, reset). It also absorbs three follow-ups: minimal cassette art, theming bubbles'
   help/list chrome, marking a queued copy of a context track in the `Q` overlay.
2. **Grill lane E** (E1 cache, E2 doctor, E3 packaging) using ROADMAP section "E". Can be the same
   session as F (separate rounds). E3 includes the daemon pin bump.
3. After grilling: spec + tickets per lane. Then **F, E1 and E2 can build in parallel** (different
   code, see ROADMAP dependency graph). E3 goes last.

## User decisions pending

- **Daemon push + pin**: where to push `lazyspotify-queue` (the daemon remote is `dubeyKartikay/go-librespot`;
  the user may need their own fork), then bump `packaging/release-manifest.yaml` from `d54890c`. Part of E3.
- **Lyrics default**: still on by default (sends track info to lrclib.net). The user wants the toggle in
  the settings menu with that note next to it; whether the default flips is a lane F grill question.
- Lane branches `lane/playback-library`, `lane/ux` and `cloud/finish-lanes-c-d` (local + origin) are
  merged and can be deleted; left in place until the user says so.

## Known gaps carried forward

- Resume: if the paused load fails, the pending seek stays until the next metadata event (`ponytail:` comment in `core/session`).
- Daemon can take ~30 s to connect when a Spotify access point times out. E2 candidate (startup feedback).
- `v` (visualizer) and `y` (lyrics) only work with the media panel closed.
- Daemon queue listing shows at most 32 upcoming entries.
- `/player/output` with nothing playing records the device without probing it (daemon `ponytail:` comment).
- Mono theme shows errors in the same white as titles; theme colour overrides can't come from env vars.

## Dev setup (already done on this machine)

`make daemon` (needs `libasound2-dev libogg-dev libvorbis-dev libflac-dev libmpg123-dev`), then
`make run`. `make build` compiles in the local daemon path when `target/lazyspotify-librespot` exists.
Logs: `~/.config/lazyspotify/lazyspotify.log`, `daemon.log`.
Architecture explainer for the user: https://claude.ai/artifact/8N8hjJMZWVuuE1bXmQgrMf

## Opening prompt for the next session

> Read `.scratch/HANDOFF.md`, `CLAUDE.md`, `.scratch/ROADMAP.md` and `.scratch/DECISIONS.md`.
> Continue as orchestrator: grill lane F (settings menu) with `/grilling`, then lane E, then write
> both specs + tickets and build F, E1, E2 in parallel.
