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

## State (2026-12-11)

| Lane | State |
|---|---|
| A Foundation | done, merged to local `main` |
| B Headline (history/Recent, resume, visualizer) | done, merged to local `main` |
| C Playback & library | **grill round 1 asked, answers pending** (below) |
| D UX, E Robustness & shipping | backlog |

Local `main` is ahead of `origin/main` and unpushed. Branch `main` is checked out in the main checkout.

## Lane C: where the grill stopped

Round 1 was put to the user. Re-ask it (or ask whether they accept all recommendations):

1. `a` queues the track; on an album/playlist, all its tracks in order (cap 100). Confirmation
   "Queued: <name> (N tracks)" in the player display.
2. `Q` opens a queue overlay: "Next up" (user-added) then "Next from <context>" (next 20). `esc` closes.
3. `enter` jumps to that track, dropping skipped queued items. `x` removes a user-added track only
   (needs a daemon change).
4. Queue is not persisted across restarts.
5. `r` cycles off → repeat all → repeat one; `⟳` / `⟳1` beside the shuffle indicator; initial state from the daemon.
6. `L` and `+` act on the selected row when a list has focus, else on the playing track.
7. ♥ beside the playing track's title only (no per-row hearts, to save Web API quota). Failed like
   rolls back with a short error.
8. `+` picker: editable playlists only, type to filter, ✓ when it already contains the track,
   duplicate asks "Already in <name>, add again? y/n".
9. `o` lists system audio outputs; choice applies immediately and persists. Audio backend auto-detected
   (pulse if `pactl info` works, else alsa), config can override.

Expect a short round 2 after the answers, then spec + tickets.

### Lane C technical facts already gathered

- Daemon checkout: `../go-librespot` (fork `dubeyKartikay/go-librespot`), at the pinned commit
  `d54890c` from `packaging/release-manifest.yaml`. Daemon work goes on a branch there; the app
  ticket that needs it is blocked by it. Rebuild with `make daemon`.
- Daemon already exposes: `/player/add_to_queue`, `/player/repeat_context`, `/player/repeat_track`,
  `/player/output`, `/library/liked`, `/library/playlists`, `/library/playlists/add_tracks|remove_track|contains`,
  `/status`. API spec: `../go-librespot/api-spec.yml`.
- Missing in daemon: `GET /player/queue` and queue item removal. Queue lives in
  `p.state.player.NextTracks` (`daemon/player.go`, `setQueue`), so both are feasible.
- `/player/next` takes no URI: jumping to a queued track means either a daemon change or repeated `next`.
- The daemon loads tracks asynchronously; follow-up commands must wait for the `metadata` event
  (see `CLAUDE.md`). The fake daemon doesn't model this, so assert request order in tests.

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
