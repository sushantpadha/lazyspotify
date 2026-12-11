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

## State (2026-12-11, session 3: cloud session, user's local Claude Code out of usage)

Session 3 ran in a cloud container via Claude Duet, with no access to `../go-librespot`, the built
daemon, or a Spotify login. Everything below was done there and is on branch
`cloud/finish-lanes-c-d` on GitHub (main is untouched on origin; fast-forward locally after review).

| Lane | State |
|---|---|
| A, B, C | done, merged to `main` |
| D UX | **merged to `main`** (D01-D05 + review fixes + D06 themes). Needs hand test. |
| E | backlog |

Done in session 3:
1. Merged `main` into `lane/ux` (conflicts in `app_config_test.go`, `app/model.go`, `app/update.go`,
   `common/keys.go`, resolved keeping both lanes: two config tests, both field sets, lyrics +
   features in the message chain and on player events, all keys in help).
2. **Cross-lane bug fixed** (`366f07c`): lane C feature keys (`a`, `L`, `+`, `Q`) fired while typing
   in lane D's list filter (`f`), e.g. typing "a" queued the selected track. `textInputFocused()`
   now includes `mediaCenter.TypingActive()`. Test: `TestFilterTypingDoesNotTriggerFeatureKeys`.
3. Merged `lane/ux` into `main` (`18add86`).
4. D06 themes built on `t/d06-themes` by a subagent, merged (`7700c45`). See
   `.scratch/ux/issues/06-themes.md` Comments for colour keys and judgment calls.
5. `make build`, `go vet ./...`, `go test -race ./...` green on `main` after each merge.

## Session 4 (local) progress

Steps 1, 2 and 4 below are done: cloud branch fast-forwarded into local `main`; daemon review fixes
were already committed on `lazyspotify-queue` (0153feb, 91fa30b, e3c7055) and `make daemon` rebuilt;
D06 reviewed (9 findings, 6 fixed in t/d08-theme-fixes + 279f74b YAML quote hint). Tests green.
Now at step 5 (playtest with the user).

Playtest round 1 (user): "queue doesn't work". Root cause: daemon queue listing returned empty names
(metadata fetcher is nil unless `metadata.enabled`), so the overlay showed "Unknown track". Fixed in
daemon `3ba8478` (own small name cache), `make daemon` rebuilt; needs a restart + retest. The other
symptoms (context track played, one queued entry left) were correct playback: the queued track was
also the next-but-two playlist track. Possible app follow-up: mark a queued copy of a context track.
Local `main` pushed to `origin/main` (fast-forward, user OK). User wants a **settings menu** (lane F
in ROADMAP) grilled and specced in a fresh session; lyrics toggle there with an lrclib.net note. Step 3 (pin bump) waits on the user pushing the daemon.

## Next steps (local session, in order)

1. **Get the cloud work**: `git fetch origin && git checkout main && git merge --ff-only origin/cloud/finish-lanes-c-d`.
   If local `main` has commits not on origin (it should not; origin/main was `0fe1f6e`), merge instead
   and rerun the tests.
2. **Daemon review fixes** (skip_to race, output restore, add_to_queue 400) on branch
   `lazyspotify-queue` in `../go-librespot`: check `git log` there, finish if needed, then `make daemon`.
3. **Pin bump**: `packaging/release-manifest.yaml` still pins daemon `d54890c`, which lacks the queue
   endpoints. Push the daemon branch (user's call) and bump the pin, or note it for lane E.
4. **Review D06**: `/code-review medium` on `0fe1f6e..main -- ui/v1/theme core/utils ui/v1` (themes were
   not reviewed; the D01-D05 review already happened in session 2). One fix round.
5. **Playtest**: user runs `make run` with the checklist below. Fix reports (check
   `~/.config/lazyspotify/lazyspotify.log` and `daemon.log` first).
6. **Present**: short summary for the user from `.scratch/DECISIONS.md` (top section first), then
   update ROADMAP (C, D → done, delete their backlog sections) and add lessons to `CLAUDE.md`.

## Try-by-hand checklist (for the user)

Panel closed (player view):
- `r` cycles repeat off → ⟳ → ⟳1; `L` likes the playing track (♥ appears), again unlikes.
- `+` opens playlist picker: type to filter, ✓ on playlists that already have it, `enter` adds
  (asks y/n on a ✓ row). `o` opens output picker; choice survives restart.
- `Q` shows queue: "Next up (queued)" then "Next from …"; `enter` jumps, `x` removes a queued item.
- `y` toggles lyrics under the controls; synced lyrics highlight and follow. `v` visualizer.
- `ctrl+l` redraws.
Panel open (`P`):
- `a` on a track/album/playlist queues it ("Queued: …"). `L`/`+` act on the selected row.
- `f` filters the current list; type `a`, `L`, `+`, `Q` and check nothing is queued/liked.
  `esc` restores, `enter` plays the match.
- Emoji / CJK track names don't break row widths.
Config (`~/.config/lazyspotify/config.yml`):
- `theme: {name: gruvbox}` and `mono`; `theme.colors.accent: "#ff0000"`; a bad name falls back to
  default and logs a warning.
- `hooks.on_track_change: ["notify-send", "{title}", "{artist}"]` fires on track change;
  `$XDG_RUNTIME_DIR/lazyspotify/now-playing.json` updates.
- `lyrics.enabled: false` hides lyrics.

## Known gaps carried forward

- Resume: if the paused load fails, the pending seek stays until the next metadata event (`ponytail:` comment in `core/session`).
- Daemon can take ~30 s to connect when a Spotify access point times out. Candidate for lane E (better startup feedback).
- `v` (visualizer) only works with the media panel closed, like the other transport keys.
- Themes: Bubbles' own help bar and list chrome stay grey in every theme (theming them would change `default`).
- Existing goldens strip ANSI; colour regressions are only caught by `ui/v1/app/testdata/theme_*.ansi.golden`.

## Dev setup (already done on this machine)

`make daemon` (needs `libasound2-dev libogg-dev libvorbis-dev libflac-dev libmpg123-dev`), then
`make run`. `make build` compiles in the local daemon path when `target/lazyspotify-librespot` exists.
Architecture explainer for the user: https://claude.ai/artifact/8N8hjJMZWVuuE1bXmQgrMf

## Opening prompt for the next session

> Read `.scratch/HANDOFF.md`, `CLAUDE.md`, `.scratch/ROADMAP.md` and `.scratch/DECISIONS.md`.
> Check the daemon queue fix landed (`git log lazyspotify-queue` in `../go-librespot`), finish the
> playtest, then grill lane F (settings menu) with `/grilling` and write its spec + tickets.
