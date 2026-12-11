# 08 Review fixes (lane C, app side)

Status: resolved
Branch: t/c08-fixes

Findings from the lane C review. Daemon-side fixes run in parallel in ../go-librespot (ticket 09).
Each fix gets a regression test where practical.

1. Queue overlay: ignore `enter`/`x` while a queue action is in flight (double-press sends two
   skip_to/remove; with duplicate tracks a double `x` removes both copies).
2. Lane C POSTs (`postJSON` in `librespot/api_client_lane_c.go`, or wherever lane C POSTs go)
   must not be retried on 5xx — only on transport errors where the request never got a response.
   Leave the existing transport calls (play/next/seek/…) unchanged. Reason: a retried
   `/player/output` returns 200 after a failed reopen (bad device saved), and a retried
   `add_tracks` can add a track to a playlist up to 4 times.
3. `o`: if SetOutput fails, re-POST the previous device (best effort) and don't save. On player
   ready, re-apply a saved device only if `output.List` still lists it; otherwise clear the saved
   choice (log only).
4. `a` with nothing playing (no current track/context known to the app): notice
   `Play something first`, send nothing. Also: the daemon will now answer 400 for add_to_queue
   with no context; show `Play something first` for that too.
5. Playlist picker: show rows as soon as `/library/playlists` returns; fill `✓` marks as
   `contains` results arrive (overlay `SetSections` keeps the cursor). Each contains call gets its
   own timeout (5 s), max 8 concurrent. A row whose lookup failed or is still pending: `enter`
   asks `Couldn't check <name>, add anyway? y/n`.
6. `core/player` `post`: treat HTTP 204 (daemon "no session") as `ErrNoSession`, not success.
7. Typed `StatusError{Code int}` from `post`; check with `errors.As` instead of matching
   "status 409" in queue.go.
8. Output picker must not open over another overlay (`m.overlay != nil` → drop the result), like queue does.
9. `librespot/librespot_config_test.go`: stub the command runner for every test (e.g. `TestMain`) so no test runs the real `pactl`.
