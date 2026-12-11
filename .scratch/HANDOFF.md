# Handoff: orchestrating the remaining lanes

Read this first in a fresh session, then `CLAUDE.md` and `.scratch/ROADMAP.md`.

## Your role

You are the orchestrator. The user decides **features and UX only** and does not want to be
involved in analysing the app. You own everything technical: reading code, specs, tickets,
delegation to subagents, merging, review, fixes. Never ask the user a codebase question; look it up.

The per-lane flow is in `.scratch/ROADMAP.md` ("Per-lane flow"). In short:

1. Grill the user with `/grilling` (rounds of numbered questions, each with a recommendation; "yes" accepts).
2. Write `.scratch/<lane>/spec.md` + `issues/NN-*.md` yourself. Branch `lane/<slug>` from `main`, commit them.
3. Per ticket: `git worktree add -b t/<lane><NN>-<slug> .claude/worktrees/<lane><NN>-<slug> lane/<slug>`,
   then a background `general-purpose` subagent told to work only in that path, test-first,
   `make build` + `go vet ./...` + `go test -race ./...` green, commit, set `Status: resolved`.
   Run unblocked tickets in parallel. When two parallel tickets touch the same hot files, tell the
   later one to `git merge lane/<slug>` in its worktree before its final commit.
4. Merge each ticket into the lane branch (`--no-ff`), rerun tests, remove the worktree and branch.
5. `/code-review medium main...lane/<slug>`, then one fix round via subagents (expect ~10 findings).
6. Give the user a short "try by hand" checklist. They run `make run`. Fix what they report
   (check `~/.config/lazyspotify/lazyspotify.log` and `daemon.log` first).
7. On "merge X": merge lane into local `main` (never push unless asked), add lessons to `CLAUDE.md`,
   mark the lane `done` in the roadmap and delete its backlog section.

Do not use the Agent tool's `isolation: worktree`: it branches from `origin/main`, which lacks local work.

## State (2026-12-11, session 2: user away, orchestrator decides)

User asked for lanes C and D to be finished autonomously, decisions logged in
`.scratch/DECISIONS.md` (ranked by doubt) and raised when they return.

| Lane | State |
|---|---|
| A, B | done, merged to local `main` |
| C Playback & library | building on `lane/playback-library`; spec + tickets in `.scratch/playback-library/` |
| D UX | building on `lane/ux`; spec + tickets in `.scratch/ux/` |
| E | backlog |

Ticket status lives in each ticket's `Status:` line. Daemon ticket C01 is on branch
`lazyspotify-queue` in `../go-librespot` (unpushed). Plan: C02 plumbing first, then C03-C07 in
parallel; D01/D02/D05 first, then D03/D04; D06 themes after lane C lands on `main`.

## Known gaps carried forward

- Resume: if the paused load fails, the pending seek stays until the next metadata event (`ponytail:` comment in `core/session`).
- Daemon can take ~30 s to connect when a Spotify access point times out. Candidate for lane E (better startup feedback).
- `v` (visualizer) only works with the media panel closed, like the other transport keys.

## Dev setup (already done on this machine)

`make daemon` (needs `libasound2-dev libogg-dev libvorbis-dev libflac-dev libmpg123-dev`), then
`make run`. `make build` compiles in the local daemon path when `target/lazyspotify-librespot` exists.
Architecture explainer for the user: https://claude.ai/artifact/8N8hjJMZWVuuE1bXmQgrMf

## Opening prompt for the next session

> Read `.scratch/HANDOFF.md`, `CLAUDE.md` and `.scratch/ROADMAP.md`. Continue as orchestrator with lane C:
> re-ask grill round 1 from the handoff.

## Stop point (usage limit, 2026-12-11)

- Lane C: built, reviewed, fixed, **merged into local `main`** (tests green with -race).
- Lane D (`lane/ux`, worktree `.claude/worktrees/lane-ux`): tickets 01-05 + review fixes done and
  green, **not yet merged**. `git merge main` into lane/ux conflicts in `core/utils/app_config_test.go`,
  `ui/v1/app/model.go`, `ui/v1/app/update.go`, `ui/v1/common/keys.go` (both lanes added fields,
  keys, config). Merge was aborted; redo it, keep both sides, run `make build && go test -race ./...`,
  then merge lane/ux into main.
- D06 themes not started (ticket `.scratch/ux/issues/06-themes.md`), runs after lane D lands.
- Daemon review fixes (skip_to race, output restore, add_to_queue 400) were running on branch
  `lazyspotify-queue` in `../go-librespot`; check `git log` there, then `make daemon`.
- Then: update ROADMAP status, lessons into CLAUDE.md, give the user the try-by-hand list.
