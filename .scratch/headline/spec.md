# Headline features (lane B)

Status: ready-for-agent

## Behaviour (agreed with the user)

### B1 Play history + Recent panel
- A track counts as **played** once it has actually played for 30 s or 50% of its duration,
  whichever comes first. Paused time and skipped-over time don't count.
- **Recent** is a 5th panel beside Playlists / Tracks / Albums / Artists, with two views:
  - **Tracks**: one row per track at its most recent play, `Title — Artist · 3h ago`.
  - **Contexts**: albums/playlists recently played from, `Name · 3h ago`.
  - `R` (only while Recent has focus) flips Tracks ⇄ Contexts. Opens on Tracks. The panel
    updates live as plays are recorded.
- `enter` on a track replays it inside its original album/playlist. Tracks heard outside an
  album/playlist (search, Liked Songs) play alone.
- `enter` on a context plays it starting at the track last played in it.
- Relative time: `just now` (<1 min), `12m ago`, `3h ago`, `yesterday`, `4d ago` (<7 d), then
  the date `2026-12-01`.
- Keeps the last 500 plays (`history.max_entries`). `history.enabled: false` stops recording
  and hides nothing else. No in-app clear.

### B2 Resume last session
- On startup, once the player is ready, the last track is loaded **paused** at the saved
  position, inside its context, with shuffle restored. The user presses play.
- Saved on clean quit and every 15 s while playing.
- If loading fails (track/playlist gone), start with nothing loaded, no error shown.
- `session.resume: true` by default. Never auto-plays.

### B3 Visualizer
- 2-row strip of `▁▂▃▄▅▆▇█` bars directly above the help line, also in zen mode. Hidden when the
  terminal is too short for it.
- On by default when `cava` is on `PATH`. `v` toggles; the on/off choice persists across
  restarts (core/state). `visualizer.enabled: false` in config disables it entirely.
- `cava` missing: no strip, one log line, and `?` help shows `v visualizer (install cava)`.
- Paused: bars freeze. Quit, crash or kill of the app never leaves a `cava` process.

## Technical decisions

- **Time is injected.** The harness drops `tea.Tick`, so nothing may read wall time directly.
  `core/history` and `core/session` take a `now func() time.Time`. The app advances them from
  the existing ticker message and player events; tests call them with fixed times.
- **Play counting** is driven by `playing`/`paused`/`seek`/`stopped`/`metadata` events plus the
  injected clock: accumulate playing time per current track; record once when the threshold is
  crossed (checked on each event and each tick). A track is recorded at most once per play-through.
- **Context**: the `metadata` event carries `context_uri`. Only `spotify:album:` and
  `spotify:playlist:` contexts are kept (same rule as `Player.PlayTrack`); others mean "plays alone".
  **Context names**: album name from metadata; playlist name from a stash
  `{context_uri → display name}` filled when playback starts from the UI. Unknown → `Playlist`.
  Names are stored with each history entry so the Contexts view survives restarts.
- **Storage**: `core/state` files `history.json`, `session.json`, `visualizer.json`.
- **Config**: new keys in `core/utils/app_config.go` (`history.enabled`, `history.max_entries`,
  `session.resume`, `visualizer.enabled`, `visualizer.fps` cap 30). Plus a test seam so tests can
  substitute config without touching the user's files (CLAUDE.md lesson).
- **Resume request sequence**: `POST /player/play {uri: context, skip_to_uri: track, paused: true}`
  (or `{uri: track, paused: true}` with no context), then `/player/seek` to position, then
  `/player/shuffle_context` if shuffle was on. Never `/player/playpause` or `resume`.
- **Visualizer** in a new package `ui/v1/visualizer`. Runs `cava -p <generated cfg>` with raw ascii
  output (`ascii_max_range=8`, bars = width/2, capped). Own process group, killed on quit; restarted
  with a new bar count on resize (debounced). Frames arrive as `tea.Msg`. Binary looked up on PATH,
  so tests use a fake `cava` script in `testdata`.
- Hot files (`app/model.go`, `update.go`, `view.go`, `common/keys.go`, `mediapanel/model.go`) get
  wiring only. Logic lives in `core/history`, `core/session`, `ui/v1/visualizer`, and a Recent
  list/panel component.

## Tickets

| # | Ticket | Blocked by |
|---|---|---|
| 01 | config keys + test config seam + `R`/`v` key bindings | — |
| 02 | `core/history`: play counting, store, queries | — |
| 03 | Recent panel UI + app wiring | 01, 02 |
| 04 | `core/session` resume + app wiring | 01, 03 |
| 05 | visualizer | 01 |
