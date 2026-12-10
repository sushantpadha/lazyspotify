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
| A Foundation | `foundation` | building | First. Blocks all build work. |
| B Headline | `headline` | backlog | B2 needs B1. |
| C Playback & library | `playback-library` | backlog | C1 needs a daemon change first. |
| D UX | `ux` | backlog | |
| E Robustness & shipping | `shipping` | backlog | E3 last: packages whatever landed. |

---

# Backlog

Upstream issue numbers are noted where a feature closes one. Sizes: `XS`–`L`.

## Dependency graph / lanes

```
A0 harness ─┬─> everything
A1 state ───┼─> B1 history ─> B2 resume
            ├─> C1 queue (persist)        E1 cache
Lane B: B3 visualizer (independent after A0)
Lane C: C2, C3, C4, C5 (independent after A0; C1 needs daemon change first)
Lane D: D1, D2, D3, D4, D5, D6
Lane E: E2, E3 (E3 last: packages whatever landed)
```

Day 1: A0, A1, D1, E3 skeleton. Days 2–3: lanes B/C/D in parallel. Day 4: E1, E2, polish, release.

---

## A — Foundation

### A0. Test harness: fake daemon + view snapshots  `M`
**Why:** nothing else can be verified without it.
- `internal/testkit/fakedaemon`: `httptest.Server` implementing the daemon endpoints the
  app calls, with a recorder of received requests and a controllable `/events` websocket
  (`Emit(models.PlayerEvent)`).
- Fake Web API client behind an interface (`spotify.Client` → interface) with fixture pages.
- Snapshot tests of `app.Model.View()` at fixed sizes (80×24, 120×40) using golden files
  (`-update` flag).
- **Done when:** a test boots the app model against the fake daemon, emits a `metadata`
  event and asserts the now-playing title appears in the rendered view.

### A1. `core/state`: persistent local state  `S`
- Dir: `$XDG_STATE_HOME/lazyspotify` (fallback `~/.local/state/lazyspotify`); macOS →
  `~/Library/Application Support/lazyspotify/state`.
- API: `Load[T](name) (T, error)`, `Save[T](name, v)`. Atomic writes (temp file + rename),
  `0600`, a `version` field, corrupt file → moved to `<name>.corrupt-<ts>` (mirror the
  existing file token store behaviour).
- **Done when:** concurrent `Save` calls never produce a torn file (test with goroutines),
  and a corrupt file is quarantined and an empty value is returned.

---

## B — The headline features

### B1. Play history + "Recent" panel  `M`
- Hook `applyPlayerEvent` (`EventTypeMetadata`) → `history.Record(entry)`: `uri`,
  `context_uri`, name, artists, album, `played_at`.
- Only count a play after 30 s or 50% of the track (whichever first). Use `playing`/`seek`
  events and a ticker, not the metadata event alone.
- Context names: the metadata event has the album name but not the playlist name. When
  playback starts from the UI, stash `{context_uri → display name}` and look it up when recording.
- New `common.Recent` list kind, added as a 5th panel. Two sub-views toggled with `tab`:
  **Tracks** (deduped, most recent first) and **Contexts** (albums/playlists most recently
  played from). `enter` replays via the existing `PlayTrack(uri, contextURI)`.
- Cap at 500 entries (config `history.max_entries`); `history.enabled: false` disables
  recording entirely.
- **Done when:** fake-daemon test plays 3 tracks (one skipped under 30 s) → panel shows 2,
  in the right order, and survives a restart.

### B2. Resume last session  `S`  (needs B1)
- On clean quit (and every 15 s while playing), save `{uri, context_uri, position_ms}`.
- On startup, once the daemon is ready: `Play(context, skip_to=uri, paused=true)` then
  `Seek(position)`. The user presses play to continue.
- Config `session.resume: true|false`. Never auto-start audio.
- **Done when:** test asserts the exact daemon request sequence and that no `resume`
  request is sent.

### B3. Visualizer strip (cava)  `M`
- New package `ui/v1/visualizer`. Spawn `cava -p <generated cfg>` with
  `[output] method=raw, raw_target=/dev/stdout, data_format=ascii, ascii_max_range=8`
  and `bars` = terminal width / 2. Parse lines → `[]int` → `tea.Msg`.
- Render one or two rows of `▁▂▃▄▅▆▇█` as a layer above the help line in `app/view.go`.
  Hide it when the terminal is too short.
- Lifecycle: start lazily, kill on quit (no orphans; use process groups). Restart with new
  bar count on resize (debounced). When paused, freeze the frame and stop the redraw tick.
- If `cava` isn't in `PATH`, disable silently, with one log line and a hint in `?` help.
- Config: `visualizer.enabled`, `height` (1–3), `fps` (cap 30), `color`.
- **Done when:** a fake `cava` script in testdata drives a golden snapshot. Killing the app
  leaves no `cava` process (test with `pgrep` in an integration test, skipped if not Linux).

---

## C — Playback & library (via the daemon)

### C1. Queue  `L`  (cross-repo, closes part of upstream #37)
- **Daemon:** add `GET /player/queue` that returns the upcoming tracks from player state
  (`NextTracks`): `uri`, `name`, `artists`, `provider` (`queue` = user-added vs `context`).
  Also add `POST /player/queue/clear` if the state machine allows it. Update OpenAPI spec +
  generated code + tests in the daemon repo. Also emit a `queue` websocket event on change
  if cheap.
- **App:** `a` on any track/album/playlist row → `add_to_queue` (for album/playlist, resolve
  tracks and enqueue in order, capped at 100). Show a toast: "Queued: X".
- `Q` opens an overlay: "Next up (queued)" then "Next from <context>". `enter` jumps to that
  track (`next` with uri if supported, otherwise repeated `next`). `x` removes the item only if
  the daemon supports removal; otherwise hide `x`.
- **Done when:** both repos are green, and an app test enqueues 2 tracks and sees them in the
  overlay in order.

### C2. Repeat modes  `S`  (rest of upstream #37)
- `r` cycles off → context → track via `/player/repeat_context` and `/player/repeat_track`.
  Read initial state from `/status`.
- Indicator next to the shuffle state in the player/display (`⟳`, `⟳1`).
- **Done when:** the test asserts the request sequence over 3 presses and the indicator in a snapshot.

### C3. Like / Liked Songs  `S`  (closes upstream #57)
- `L` toggles like on the current track, or on the selected row when a list has focus,
  via `POST /library/liked`. Show a heart in the now-playing display. Fetch liked state on
  each `metadata` event (`GET /library/liked?uris=`), cached per URI for the session.
- Optimistic update, rolled back on error with a toast.
- **Done when:** a test covers the toggle, the rollback on a 500 response, and the heart in the snapshot.

### C4. Add to playlist  `M`
- `+` opens a picker of the user's editable playlists (`/library/playlists`), with a
  type-to-filter input. Mark playlists that already contain the track
  (`/library/playlists/contains`) with ✓. `enter` adds the track; `enter` on a ✓ row asks
  to confirm a duplicate.
- **Done when:** the test covers filtering, ✓ marks and the add request body.

### C5. Audio backend + output device  `M`  (closes upstream #48)
- Make `audio_backend` configurable (`alsa` | `pulseaudio`, plus `audio-toolbox` on macOS).
  Today `librespot_config.go` hardcodes it and regenerates the file on every start, which
  is the cause of #48. Default to `pulseaudio` when `pactl info` succeeds, else `alsa`.
- `o` opens a device picker (ALSA: parse `aplay -L`; Pulse: `pactl list short sinks`) →
  `POST /player/output {device}`. Persist the last choice in A1 state.
- **Done when:** config round-trip tests pass, and the picker test mocks the command output.

---

## D — UX

### D1. Redraw hotkey  `XS`  (closes upstream #52)
`ctrl+l` triggers a full clear-and-repaint (`tea.ClearScreen`). Add it to help.

### D2. Wide-char / emoji safe rendering  `S–M`  (closes upstream #51)
- Audit every truncation/padding path (`medialist`, `displayscreen`, `mediapanel/view.go`,
  cassette title) and route it through one `textutil.Truncate(s, cells)` using display width
  (`clipperhouse/displaywidth` is already a dependency). Handle ZWJ emoji, CJK and combining marks.
- **Done when:** table-driven tests cover 🎵, 👨‍👩‍👧, 日本語, `é`, and no snapshot row
  exceeds the terminal width.

### D3. Filter within current list  `S`
`f` opens an inline fuzzy filter over loaded rows (client-side, no API calls). `esc` clears
it, `enter` selects. Don't confuse with `/` (Spotify search). Fetch remaining pages first
if the list is under 500 items.

### D4. Lyrics  `M`  (closes upstream #42)
- Source: LRCLIB (`lrclib.net/api/get` by track, artist, album, duration). No key needed.
  Cache results in A1 state (including "not found").
- `y` toggles a lyrics pane in the info viewport. Synced LRC highlights the current line
  and auto-scrolls. Plain lyrics just scroll. Network failure gives a quiet "no lyrics".
- Config `lyrics.enabled`, `lyrics.provider` (an interface so another provider can be added later).
- **Done when:** LRC parser tests pass, and a snapshot with a fixture LRC at position 42 s
  highlights the right line.

### D5. Track-change hooks  `S`
- Config `hooks.on_track_change: ["notify-send", "{title}", "{artist}"]` (argv form, never
  a shell string). Env vars `LS_TITLE`, `LS_ARTIST`, `LS_ALBUM`, `LS_URI` are set too.
  Run async, with a 2 s timeout and errors logged.
- Also write `$XDG_RUNTIME_DIR/lazyspotify/now-playing.json` for waybar/polybar.
- **Done when:** a test hook script writes its argv to a temp file and the test asserts it.

### D6. Themes + alternate cassette art  `M`  (closes upstream #35, optional)
Pull the hardcoded colours in `player`, `medialist` and `displayscreen` into a `theme` struct.
Config `theme: default|gruvbox|mono` plus per-key overrides. Ship one alternative player
art (`player.style: cassette|minimal`).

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

---

## Out of scope (for now)
Local files / other providers (upstream #14), proxy support (#40), macOS-specific issues
(#50), NixOS packaging (#61). Each is either large or not relevant to Ubuntu users.
