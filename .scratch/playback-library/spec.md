# Playback & library (lane C)

Status: ready-for-agent

Grill round 1 recommendations accepted (see `.scratch/DECISIONS.md`). Backlog source: ROADMAP "C".

## Behaviour

### Key scope (applies to all lane C keys)
- **Target item**: while the media panel is open, `a`, `L` and `+` act on the **selected row**
  of the focused list. While it is closed, `L` and `+` act on the **playing track**; `a` does
  nothing. Keys never fire while a text input (search, picker filter) has focus.
- `r` and `o` work only with the media panel closed, like `s` shuffle.
- `Q` works in both states.
- Short confirmations and errors appear in the player display (the scrolling title box), then the
  display returns to the song after the usual display timeout. Call this a **notice**.

### C1 Queue
- `a` on a track row queues it. On an album or playlist row, queues all its tracks in order,
  capped at 100. Notice: `Queued: <name>` or `Queued: <name> (N tracks)`. On an artist row:
  notice `Can't queue an artist`.
- `Q` opens the **queue overlay** (centered box over the app): section "Next up" (user-added
  items, in order), then "Next from <context name>" (next 20 context tracks). Rows show
  `Title — Artist`. Empty queue and no context: `Nothing queued`.
- In the overlay: `j/k`/arrows move, `enter` jumps to that track (items before it are dropped:
  skipped user-added items are removed, skipped context tracks are passed over), `x` removes a
  user-added item (no-op on context rows), `esc` or `Q` closes. The overlay refreshes after each
  action and on each `metadata` event while open.
- Queue is not persisted.

### C2 Repeat
- `r` cycles off → repeat all (context) → repeat one (track) → off.
- Indicator next to the shuffle indicator: `⟳` for all, `⟳1` for one, nothing when off.
- Initial state read from daemon `GET /status` once the player is ready; kept in sync from
  `repeat_context` / `repeat_track` websocket events if the daemon sends them.

### C3 Like
- `L` toggles like on the target track. A `♥` shows beside the playing track's title in the
  player display when liked. No per-row hearts.
- Liked state of the playing track is fetched on each `metadata` event (cached per URI for the
  session). Toggle is optimistic; on error it rolls back and shows notice `Couldn't update Liked Songs`.
- Notices: `Liked <title>` / `Removed <title> from Liked Songs`.
- `L` on a non-track row (album/playlist/artist): notice `Select a track to like`.

### C4 Add to playlist
- `+` on the target track opens the **playlist picker** overlay: the user's editable playlists
  (owned or collaborative), type-to-filter input at top, `✓` on playlists that already contain the
  track. `enter` adds, notice `Added to <playlist>`. `enter` on a `✓` row first asks
  `Already in <name>, add again? y/n`. `esc` closes.
- `+` on a non-track row: notice `Select a track to add`.

### C5 Output device
- Audio backend: config `librespot.daemon.audio_backend` (`""` = auto, `alsa`, `pulseaudio`).
  Auto: `pulseaudio` if `pactl info` exits 0, else `alsa` (darwin stays `audio-toolbox`).
  Fixes upstream #48 (backend was hardcoded and the daemon config regenerated each start).
- `o` opens the **output picker**: devices for the active backend (pulse: `pactl list short sinks`,
  name column; alsa: `aplay -L` non-indented lines), first row `System default`. The current
  device is marked `●`. `enter` applies immediately via `POST /player/output {device}`, persists
  the choice in `core/state` (`output.json`), notice `Output: <device>`. On startup a saved
  non-default device is re-applied once the player is ready; on error the app logs it and stays
  on the default device, no notice.

## Technical decisions

- Daemon work (C1) is in `../go-librespot` on branch `lazyspotify-queue` (from `d54890c`). New:
  - `GET /player/queue?limit=20` → `{"tracks":[{"uri","name","artists":[...],"provider":"queue"|"context"}]}`
    — all user-queued items first, then up to `limit` context items, in play order.
  - `POST /player/queue/remove {"index": N, "uri": "..."}` → removes the user-queued item at
    position N of that list; 409/400 if uri at N doesn't match or it is a context item.
  - `POST /player/skip_to {"index": N, "uri": "..."}` → jumps to item N of that list: queued
    items before N are dropped, context items before N are skipped.
  - Optional websocket `queue` event; the app does not depend on it.
  - OpenAPI spec, handlers, tests in the daemon repo; `make daemon` in the app repo rebuilds.
- App client (`librespot/api_client.go`) gets one method per daemon endpoint used. Fake daemon
  (`internal/testkit/fakedaemon`) serves all of them with settable state and records requests.
- Liked / playlists use the daemon's `/library/*` endpoints, not the Web API. Track/album/playlist
  resolving for `a` uses `/resolver/tracks` or the existing Web API listing helpers already used by
  the app (whichever the code already uses for album/playlist tracks).
- Shared overlay component `ui/v1/overlay`: title, optional filter input, sections of rows,
  cursor, marks (`✓`, `●`), y/n confirm line, renders centred via a lipgloss layer in `app/view.go`.
  While an overlay is open it receives all keys. Hot files only get wiring.
- Logic packages: `core/queue` (optional, if needed), `core/library` (liked cache + toggle),
  `core/output` (device listing via injectable command runner, backend detection).
- State: `output.json` via `core/state`.

## Tickets

| # | Ticket | Blocked by | Model |
|---|---|---|---|
| 01 | daemon: queue list / remove / skip_to endpoints | — | Opus high |
| 02 | app plumbing: client methods, fake daemon, keys, notice, target helper, overlay component, audio backend config | — | Sonnet high |
| 03 | repeat `r` | 02 | Sonnet medium |
| 04 | like `L` + ♥ | 02 | Sonnet medium |
| 05 | add to playlist `+` | 02 | Sonnet medium |
| 06 | output picker `o` | 02 | Sonnet medium |
| 07 | queue `a` + `Q` overlay | 01, 02 | Sonnet high |
