# lazyspotify (fork)

Fork of `dubeyKartikay/lazyspotify` (Go, Bubble Tea v2 + lipgloss v2), driving its patched
daemon `dubeyKartikay/go-librespot`. Target: Ubuntu 24.04/26.04, a handful of users.

**Roadmap**: `.scratch/ROADMAP.md` holds the feature lanes, their order, per-lane status and
the full feature backlog. Read it before starting any grill, spec, ticket or implement session,
and update its status table when a lane changes phase. `.scratch/HANDOFF.md` holds the current
orchestration state and the next step; keep it current at the end of each session.

## Ground rules

- **Two repos.** `app` = this repo, `daemon` = the go-librespot fork. Only the queue feature (C1) and playlist editing (G) touch the daemon; its daemon work is done in that checkout and blocks the app-side ticket.
- **Daemon before Web API.** Web API dev-mode quota is small and shared per developer account. The app uses the daemon for queue, repeat, output, liked songs and playlist edits (`librespot/api_client_lane_c.go`). Daemon API: `../go-librespot/api-spec.yml`.
- **Hot files stay thin wiring**: `ui/v1/app/model.go`, `ui/v1/app/update.go`, `ui/v1/app/view.go`, `ui/v1/common/keys.go`, `ui/v1/mediapanel/model.go`. Logic goes in new packages. These are merge-conflict magnets when lanes run in parallel.
- **Keys are pre-allocated** (table below). A feature binds only its own key.
- **On-disk state goes through `core/state`** (A1). Every persisted file uses its `Load`/`Save`.
- **Every ticket ships tests** at the fake-daemon / view-snapshot seam (A0) once it exists. `make build` and `go test ./...` pass before a ticket is done.
- **Branches**: one per ticket, `t/<lane><NN>-<slug>`, built by a subagent in its own worktree and merged into the lane's integration branch `lane/<lane-slug>`. See the per-lane flow in the roadmap.

### Key allocation (free in `common/keys.go`)

| Key | Action | Feature |
|---|---|---|
| `a` | add selected item to queue | C1 |
| `Q` | open queue overlay | C1 |
| `r` | cycle repeat off → context → track | C2 |
| `L` | like/unlike (current track, or selected) | C3 |
| `+` | add to playlist | C4 |
| `o` | output device picker | C5 |
| `R` | recent tracks/contexts | B1 |
| `v` | toggle visualizer | B3 |
| `y` | toggle lyrics | D4 |
| `f` | filter current list | D3 |
| `ctrl+l` | force redraw | D1 |
| `,` | settings overlay | F |
| `t` | pin playlist as full-screen target | F |
| `P` | cycle panel closed → side → full | F (was toggle) |
| `tab` / `shift+tab` | full screen with a pin: switch column / cycle library tabs | F |
| `c` / `e` | create / rename playlist | G |
| `x` | remove song from playlist | G |
| `J` / `K` | move song down / up | G |
| `D` | delete / unfollow playlist | G |

## Test harness (A0) notes

- App-level tests: `newHarness(t, w, h)` in `ui/v1/app/harness_test.go`. Use `h.Key`, `h.Emit`, `h.View`, `assertGolden`; regenerate goldens with `go test ./ui/v1/app/ -update` and read the diff before committing.
- The harness runs cmds synchronously and drops every `tea.Tick`, so time never advances. Features that depend on elapsed time (history's 30 s rule, resume's 15 s save) need an injectable clock or must be driven by events, not wall time.
- `fakedaemon.Reset()` after startup drops readiness-poll requests before asserting request sequences.
- `utils.GetConfig()` and the logger load once from the real user dirs at package init. Tests vary config with `t.Cleanup(utils.SetConfig(cfg))` (not parallel-safe); don't rely on env vars.
- Time-driven features take an injected `now func() time.Time` and are advanced from `ticker.TickMsg` and player events (see `core/history`, `core/session`). In tests: `useFakeClock` + `h.listen(clk, d)`.
- Restarts: `newHarnessIn(t, dir, w, h)` reuses a state dir; `newHarnessWith(..., setup)` runs a step before startup (e.g. force a daemon error). `h.startup` holds requests sent during startup.
- External processes (cava): fake script in `testdata`, `newHarness` empties `PATH`, long-running reader cmds run in the background like `waitForPlayerEvent`.
- The real daemon loads tracks asynchronously: `/player/play` returns before the track is loaded, and a `seek`/`shuffle` sent right after is silently dropped. Wait for the `metadata` event before follow-up commands. The fake daemon doesn't model this, so assert request order around `h.Emit`.
- Album/playlist context rule: `models.IsReplayableContext`. Don't re-implement it.
- `core/state`: the envelope version is fixed; version your own data inside it.

## Orchestration notes

- Parallel tickets that touch the same hot files: tell the later finisher to `git merge lane/<slug>` in its worktree before its final commit, so it resolves its own conflicts.
- Reviews at `medium` find real bugs every lane (lane B: 10). Budget one fix round per lane.
- After merging two lanes, test their keys against each other's text inputs. Lane C's `a`/`L`/`+`/`Q`
  fired inside lane D's `f` filter because `textInputFocused()` only knew about search. Any new text
  input must be reported by `mediaCenter.TypingActive()` / `textInputFocused()`.
- View goldens strip ANSI, so they miss colour changes. Use the `theme_*.ansi.golden` files for colour.
- `core/utils` config loads before the logger: report config problems via `utils.ConfigWarnings()`.
- Lane C POSTs don't retry on 5xx (a retried `add_tracks`/`output` double-applies). Keep it that way for non-idempotent calls.
- The daemon's shared metadata fetcher is nil unless `metadata.enabled` (off in our generated config). Anything needing track names must not rely on it.
- Before calling a playtest report a daemon bug, GET `/status` and `/player/queue` on the live daemon (port 4040). The queue "skipping" report was correct playback of a queued track that was also in the context.
- Verify agent claims about third-party parsing (YAML, viper) with a throwaway test; an agent assumed an unquoted `#hex` reached the code as `""`, but viper drops the key.

- Ticket worktrees are created by the orchestrator with `git worktree add -b t/<...> .claude/worktrees/<...> lane/<slug>` and handed to subagents by path. The Agent tool's own `isolation: worktree` branches from `origin/main`, which lacks lane work.

## Agent skills

### Issue tracker

Issues live as local markdown files under `.scratch/<feature>/` (GitHub Issues are disabled on this fork). See `docs/agents/issue-tracker.md`.

### Triage labels

Default canonical labels (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`), recorded as a `Status:` line in each issue file. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
