# 02 App plumbing for lane C

Status: ready-for-agent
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
