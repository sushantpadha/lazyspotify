# 02 App plumbing for lane C

Status: resolved
Branch: t/c02-plumbing
Blocked by: —

## What
Everything the feature tickets share, so they can run in parallel without fighting over files.
1. `librespot/api_client.go` (+ `core/player` wrappers as the existing code does): methods for
   `GET /status` (repeat_context, repeat_track, shuffle fields at least), `POST /player/repeat_context`,
   `POST /player/repeat_track`, `POST /player/add_to_queue {uri}`, `GET /player/queue`,
   `POST /player/queue/remove`, `POST /player/skip_to`, `POST /player/output {device}`,
   `GET/POST /library/liked`, `GET /library/playlists`, `POST /library/playlists/add_tracks`,
   `GET /library/playlists/contains`. Exact request/response shapes from `../go-librespot/api-spec.yml`
   (queue endpoints: see spec, daemon ticket 01 implements them). Models in `librespot/models`.
2. `internal/testkit/fakedaemon`: serve all of the above with settable state (status, queue list,
   liked set, playlists + contains, output device) and record requests; settable error status per
   path already exists — reuse it.
3. `ui/v1/common/keys.go`: bindings `a` queue, `Q` queue overlay, `r` repeat, `L` like,
   `+` add to playlist, `o` output. Bound only. Add to full help in the right panel state (spec "Key scope").
4. **Notice**: one app-level helper to show a short message in the player display (reuse
   `mediaCenter.SetDisplay` path / `showActionError`), returning to the song afterwards.
5. **Target helper**: from the app, get the target item per spec "Key scope": selected row entity
   + its list kind when the panel is open, else the playing track (URI + title; add the playing
   track URI to app state from the `metadata` event if not already kept).
   Must also report whether a text input currently has focus.
6. **Overlay component** `ui/v1/overlay`: title, optional filter input (type-to-filter,
   case-insensitive substring), sections with headers, rows with optional mark (`✓`/`●`), cursor,
   y/n confirm line, empty text. Emits typed msgs for select / remove(x) / close / confirm.
   App wiring: one `overlay` field; when open it gets all key input and renders as a centred
   lipgloss layer in `app/view.go`. Golden test for its view.
7. **Audio backend config**: `librespot.daemon.audio_backend` (`""` auto | `alsa` | `pulseaudio`),
   auto = `pulseaudio` if `pactl info` exits 0 else `alsa`; darwin keeps `audio-toolbox`.
   Command execution injectable for tests. Update `librespot_config.go` and its tests.

## Done when
- Client tests against the fake daemon for every new method (request path/body, decoded response).
- Overlay unit tests: filter, cursor bounds, sections, confirm flow; one golden.
- Backend detection test with a fake runner (pactl ok → pulseaudio; fails → alsa; config override wins).
- `make build`, `go vet ./...`, `go test -race ./...` pass.

## Comments

### How to use the plumbing (for tickets 03-07)

**Where your code goes.** Each feature owns one file in `ui/v1/app/` that already exists as a stub:
`repeat.go` (03), `like.go` (04), `playlist.go` (05), `output.go` (06), `queue.go` (07). Each holds
`type xFeature struct{ noFeature }`. Add the hooks you need as methods on it (state lives in the struct);
`features.go` wires them, so you should not need to touch `update.go`, `view.go` or `model.go`
(only add fields to the view/player status where your indicator needs to render). Hooks (see `features.go`):
- `key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool)`: sees every key while no text input or overlay
  owns the keyboard (search focus is already filtered out, and so is the key that ends a search). Check
  `m.mediaCenter.IsOpen()` yourself for panel-scoped keys. Return true if the key was yours (it then does
  not reach the transport keys).
- `msg(m, msg tea.Msg) (tea.Cmd, bool)`: your async result msgs and the overlay msgs.
- `ready(m) tea.Cmd`: once the player is ready (read `/status`, re-apply the saved output).
- `event(m, ev models.PlayerEvent) tea.Cmd`: every player event, after `applyPlayerEvent`, so
  `m.songInfo.URI` is already the new track on `metadata`.

**Keys** (`common.AppKeyMap`, all bound, in full help for the right panel state): `AddToQueue` a,
`OpenQueue` Q, `Repeat` r, `Like` L, `AddToPlaylist` +, `Output` o. Use `key.Matches(msg, m.keys.Like)`.
Panel-open help lists a/L/+/Q; panel-closed help lists r/L/+/o/Q.

**Client** (`librespot.LibrespotApiClient`, file `api_client_lane_c.go`; POSTs return the HTTP status,
GETs return `(*models.X, error)`; GET on 204 returns `librespot.ErrNoSession`):
`GetStatus`, `SetRepeatContext(bool)`, `SetRepeatTrack(bool)`, `AddToQueue(uri)`, `GetQueue(limit)`,
`RemoveFromQueue(index, uri)`, `SkipTo(index, uri)`, `SetOutput(device)` ("" = default),
`GetLiked(uris)`, `SetLiked(uris, liked)`, `GetPlaylists(offset, limit)`,
`PlaylistAddTracks(playlistURI, uris)`, `PlaylistContains(playlistURI, uris)`. Models in
`librespot/models` (`Status`, `QueueTrack`/`QueueResponse`, `LikedStates`, `LibraryPlaylist(s)`,
`PlaylistContains`). The queue index is the position in the `GetQueue` list (queue items first).

**In the app use `m.player`** (`core/player/player_lane_c.go`), which returns errors:
`Status(ctx)`, `SetRepeatContext`, `SetRepeatTrack`, `AddToQueue`, `Queue(ctx, limit)`, `RemoveFromQueue`,
`SkipTo`, `SetOutput`, `Liked(ctx, uris) map[uri]bool`, `SetLiked`, `Playlists(ctx, offset, limit)`,
`PlaylistAddTracks`, `PlaylistContains(ctx, playlistURI, uris) map[uri]bool`. Run them in a `tea.Cmd`
and return your own result msg, as `shuffleCmd` does.

**Fake daemon** (`internal/testkit/fakedaemon/library.go`). Note `SetStatus(path, code)` still forces an
HTTP status; the player status is `SetPlayerStatus`. Setters: `SetPlayerStatus(models.Status)`,
`SetQueue([]models.QueueTrack)`, `SetLiked(uris...)`, `SetPlaylists([]models.LibraryPlaylist)`,
`SetPlaylistTracks(playlistURI, trackURIs...)`. Getters for what the app changed: `PlayerStatus()`
(repeat endpoints update it), `Queue()` (add_to_queue appends after the last queued item; remove and
skip_to follow the daemon spec, 409 on a mismatch; skip_to drops everything up to and including the
target), `IsLiked(uri)`, `PlaylistTracks(uri)` (add_tracks appends, duplicates allowed), `Output()`.
`Reset()` keeps this state and drops recorded requests and forced statuses.
`h.daemon.SetStatus("/library/liked", 500)` is how to test a rollback.

**Notice**: `m.showNotice("Liked Song")` shows text in the player display; ~3 s later (`noticeDuration`,
checked on the 500 ms app tick) the song comes back, or the idle banner if nothing has played.
`showActionError` now goes through it. In tests set `h.m.now` (`useFakeClock` does) and
`h.listen(clk, noticeDuration)`.

**Target**: `t, ok := m.target()` returns `target{Entity, Kind, FromRow}`. Panel open: the selected row
of the focused list (`Kind` is `common.Tracks/Albums/Playlists/Artists`; `Entity.ID` is its URI;
`Recent` rows resolve to a track, or in the contexts view to their album/playlist). Panel closed:
the playing track (`Entity.ID`=URI, `Name`=title, `Desc`=artist), `ok=false` if nothing has played.
`t.IsTrack()`. For Recent track rows `Entity.Name` is the list label "Title — Artist".
`m.textInputFocused()` is true while the search input (or an overlay filter) has focus; `handleFeatureKey`
already applies it. `m.songInfo.URI` now holds the playing track URI.

**Overlay** (`ui/v1/overlay`):
```go
o := overlay.New(overlay.Config{ID: "queue", Title: "Queue", Empty: "Nothing queued",
	Hint: "enter jump  x remove  esc close", CloseKeys: []string{"Q"} /*, Filter: true*/},
	overlay.Section{Header: "Next up", Rows: []overlay.Row{{ID: uri, Label: "Title — Artist", Mark: overlay.MarkContains, Data: anything}}})
m.openOverlay(o)            // from your key hook
o.SetSections(...)          // refresh in place; cursor stays on the same Row.ID
m.closeOverlay()            // from your msg hook, e.g. after adding to a playlist
m.overlayOpen("queue")      // is mine open (use it in your event hook to refresh)
```
While open it gets every key (ctrl+c still quits) and is drawn centred in `view.go`. Keys: up/down,
ctrl+p/n (plus j/k when there is no filter), enter, esc. Without `Filter`: `x` emits RemoveMsg and
`CloseKeys` close. With `Filter: true`: letters (including j/k/x) type into a case-insensitive
substring filter, backspace and ctrl+u edit it; arrows still move. Msgs reach your `msg` hook, each with
`Overlay` set to your `Config.ID` (ignore other IDs): `overlay.SelectMsg{Row}`, `RemoveMsg{Row}`,
`ConfirmMsg{Row, Yes}`, `CloseMsg`. The overlay only closes itself on esc/CloseKeys (via CloseMsg, which
the app handles by dropping it); select/remove/confirm leave it open until you call `closeOverlay`.
Confirm flow: in your SelectMsg handler call `o.Ask("Already in X, add again?", row)`; it shows
`<prompt> y/n`, swallows other keys, and emits `ConfirmMsg`. `m.overlay.Selected()` and `Filter()` read state.
Overlay tests: `h.m.openOverlay(...)`, then `h.Key(...)`; golden via `assertGolden`.

**Audio backend**: `librespot.daemon.audio_backend` (`""` auto, `alsa`, `pulseaudio`; unknown values act
as auto; darwin always `audio-toolbox`). Auto runs `pactl info` (3 s timeout). Code:
`audioBackendFor(goos, configured, runner)` in `librespot/librespot_config.go`; tests swap the runner
with `setCommandRunner`. Documented in the README config table. Ticket 06 can reuse the same value to
choose between `pactl list short sinks` and `aplay -L`; the resolved backend is not exported yet, so
export a small `librespot.ResolveAudioBackend(cfg)` wrapper when needed.

Not done here: the queue endpoints (`/player/queue`, `/player/queue/remove`, `/player/skip_to`) are
implemented against the shapes in the lane spec; they are not in the daemon's `api-spec.yml` on this
checkout until daemon ticket 01 lands, so verify against it before the lane merge.
