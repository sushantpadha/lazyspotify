# Robustness and shipping (lane E)

Status: ready-for-agent

Grilled 2026-12-11 (session 5, Q13–Q18). E1 and E2 are independent of each other and of lane F.
E3 goes last: it packages whatever has landed (F, G, E1, E2) and bumps the daemon pin.

## Problem Statement

Every launch refetches the whole library from the Spotify Web API, whose development-mode quota
is small and shared, so lists are slow to appear and heavy use risks rate limiting. When
something is misconfigured (no client ID, missing daemon binary, port taken, no keyring,
no audio), the user gets a terse error or a silent wait and has no way to tell which part is
broken. The daemon sometimes takes about 30 s to reach Spotify and the app shows nothing
meanwhile; when the daemon dies, the app shows one line and quits. Finally, the fork has no
release of its own: packaged builds would pin the upstream daemon, which lacks the queue
endpoints.

## Solution

- **E1:** a disk cache for Web API library pages, on by default. Lists render from the cache
  instantly and refresh in the background without moving the cursor. Pages stay fresh for 6 h;
  a playlist whose `snapshot_id` changed is refetched at once. `lazyspotify cache clear` and a
  "Clear cache" row in the settings menu wipe it.
- **E2:** `lazyspotify doctor` runs seven checks and prints ✓/✗ with a fix hint for each. Startup
  shows "Connecting to Spotify… Ns" and, after 20 s, suggests running `doctor`. When the daemon
  dies, a crash screen shows its last 20 stderr lines, suggests `doctor`, and offers `r` to
  restart the daemon without quitting.
- **E3:** each `v*` tag on the fork builds a `.deb` on GitHub Actions, smoke-tests it in an
  Ubuntu 26.04 container and publishes a GitHub Release on `sushantpadha/lazyspotify`, version
  `<upstream>+fork.N`, with the daemon pinned to a tag on `sushantpadha/go-librespot`.

## User Stories

### E1 cache
1. As a user, I want my playlists, saved albums, saved songs and followed artists to appear instantly on launch, so that I'm not waiting on the network.
2. As a user, I want cached lists refreshed in the background and the changes merged in without moving my cursor, so that fresh data never yanks the selection.
3. As a user, I want a list younger than 6 h shown from the cache without any Web API call, so that quota is saved.
4. As a user, I want a playlist whose content changed on Spotify (different `snapshot_id`) to refetch immediately even inside the 6 h, so that edits from my phone show up.
5. As a user, I want artist album lists and album track lists cached too, so that browsing back and forth is instant.
6. As a user, I want `lazyspotify cache clear` to delete the cache from the shell, so that I can recover from anything odd.
7. As a user, I want "Clear cache" in the settings menu, so that I can do the same without leaving the app.
8. As a user, I want `cache.enabled: false` to turn the cache off entirely, so that I can opt out.
9. As a user, I want `cache.ttl` configurable, so that I can trade freshness for quota.
10. As a user, I want a corrupt or old-format cache file ignored and refetched, so that the cache never breaks the app.
11. As a user, I want search results never cached, so that search is always live.
12. As a user, I want lane G playlist edits (create, rename, delete) to invalidate the cached playlist list, so that I don't see stale names.
13. As a user, I want liking a song (`L`) to invalidate the cached saved-songs pages, so that Liked Songs is right.

### E2 doctor and failure screens
14. As a user, I want `lazyspotify doctor` to check that a client ID is set, so that I know if setup is incomplete.
15. As a user, I want it to check the saved login is readable from the configured token store, so that auth problems are visible.
16. As a user, I want it to check the daemon binary resolves and `--version` runs, so that a broken install is obvious.
17. As a user, I want it to check port 4040 (the configured daemon port) is free or already held by our daemon, so that port clashes are named.
18. As a user, I want it to check the audio backend is reachable, so that "no sound" has a cause.
19. As a user, I want it to report whether `cava` is installed, as a warning not an error, so that I know why the visualizer is empty.
20. As a user, I want it to check the keyring's Secret Service is on D-Bus when the keyring token store is used, so that keyring failures are explained.
21. As a user, I want every ✗ line to carry a one-line fix hint, so that I know what to do next.
22. As a user, I want `doctor` to exit non-zero if any check fails, so that scripts and CI can use it.
23. As a packager, I want `doctor --no-network` to skip anything that needs the internet, so that the smoke test runs in a container.
24. As a user, I want startup to show "Connecting to Spotify… Ns" while the daemon connects, so that a slow start doesn't look frozen.
25. As a user, I want a hint after 20 s ("still connecting; if this keeps happening run `lazyspotify doctor`"), so that I know what to try.
26. As a user, I want a daemon crash to show the last 20 lines of the daemon's stderr, so that the actual error is visible.
27. As a user, I want the crash screen to suggest `lazyspotify doctor`, so that I have a next step.
28. As a user, I want `r` on the crash screen to restart the daemon and return to the player if it comes back, so that I don't have to relaunch.
29. As a user, I want `q` on the crash screen to quit, so that leaving is obvious.

### E3 packaging
30. As a maintainer, I want pushing a `v*` tag to build and publish a `.deb` on the fork's GitHub Releases, so that releasing is one command.
31. As a user, I want the package version to read `<upstream>+fork.N`, so that it sorts above upstream and is clearly the fork.
32. As a user, I want the `.deb` to `Recommends: cava`, so that the visualizer works out of the box but isn't forced.
33. As a maintainer, I want each release smoke-tested by installing the `.deb` in an `ubuntu:26.04` container and running `--version` and `doctor --no-network`, so that broken packages never publish.
34. As a user, I want the packaged daemon to include the queue (and G's playlist) endpoints, so that packaged builds behave like dev builds.
35. As a maintainer, I want upstream-only jobs (AUR, Homebrew, RPM, site deploy) not to run on the fork, so that releases don't fail on missing secrets.

## Implementation Decisions

### E1
- **New package `core/cache`.** Wraps the Web API library calls the app makes today (`GetUserPlaylists`, `GetSavedTracks`, `GetSavedAlbums`, `GetFollowedArtists`, `GetArtistAlbums`, `GetAlbumTracks`). Same method shapes as `spotify.SpotifyClient`, so the app swaps the client it holds for the cached one; the request handlers don't change.
- **Storage through `core/state`** under `cache/`, one file per (kind, key, page offset or cursor). Each entry records fetch time and its own data version inside the `core/state` envelope (CLAUDE.md: version your own data inside it).
- **Stale-while-revalidate.** A cached page is returned at once. If it is older than the TTL, a background refetch runs and, on success, emits a "page refreshed" message. The list model merges refreshed rows by URI, keeping the cursor on the same URI (or the same index if that URI is gone). If the refetch fails, the cached page stays and nothing is shown.
- **Snapshot invalidation.** Playlist-list pages carry each playlist's `snapshot_id`. Playlist track lists come from the daemon (`/context/tracks`), not the Web API, so they're not cached here; the `snapshot_id` is used to drop the cached playlist-list page when any refreshed playlist's snapshot differs, and is exposed so lanes F/G can tell whether a pinned playlist changed.
- **Config:** `cache.enabled` (default true), `cache.ttl` (duration, default `6h`). Invalid values warn through `utils.ConfigWarnings()` and use the default.
- **Invalidation hooks:** `cache.Invalidate(kind)` called after `L` like/unlike (saved tracks) and after lane G create/rename/remove (playlist list). `cache.Clear()` backs both the CLI and the settings row.
- **CLI:** `lazyspotify cache clear` in the existing hand-rolled `cli` dispatcher.
- **Settings row:** E1 registers the "Clear cache" action row with `core/settings` (lane F). If F hasn't landed when E1 builds, the row is added in whichever ticket lands second.

### E2
- **New package `core/doctor`.** A check is a name, a function returning ok / warn / fail plus detail, and a fix hint. The seven checks read the same `AppConfig` and resolution logic the app uses (daemon command resolution in `core/utils`, token store construction in `core/auth`). External probes (exec, D-Bus, port dial, audio device open) go through a small injectable environment struct so tests can fake them.
- **Audio check:** run the resolved daemon binary's own audio probe if it has one; otherwise check the configured backend's device is openable (ALSA: `/dev/snd` present and the default PCM opens; PulseAudio/PipeWire: the server socket exists). Keep it best effort and phrase failures as "couldn't verify".
- **Port check:** dial the configured daemon host:port. Free → ok. In use and `GET /` answers like our daemon → ok ("daemon already running"). In use otherwise → fail with the owning process if `ss` can name it.
- **Output:** one line per check, `✓` / `!` / `✗`, the name, detail, and the hint on the next line for non-ok results. Exit 1 if any fail. `--no-network` skips checks marked as needing the network (none of the seven do today except a token refresh, which doctor never performs; the flag exists for the smoke test contract).
- **Startup status.** The existing daemon readiness wait reports elapsed seconds to the start screen via the ticker; after 20 s the hint line appears. Driven by `ticker.TickMsg` with an injectable clock (CLAUDE.md: harness drops `tea.Tick`).
- **Crash screen.** `core/daemon` keeps a bounded tail of stderr already (last line only); extend it to the last 20 lines. The fatal error path for a daemon exit no longer quits: it shows a crash view with the lines, the doctor hint and `r restart · q quit`. `r` calls the existing `DaemonManager.RestartDaemon` and returns to the readiness wait. Other fatal errors keep today's quit behaviour.

### E3
- **Daemon release:** tag the daemon fork at the commit the app needs (e.g. `v0.8.0-lazyspotify.1`), push the tag to `sushantpadha/go-librespot`.
- **Manifest:** `packaging/release-manifest.yaml` points `daemon_repo` at the fork, `daemon_tag` at that tag, `daemon_commit` at its commit. The validator already refuses commit-only pins.
- **Versioning:** `lazyspotify_version` becomes `<upstream>+fork.N`; `debian/changelog` gets a matching entry. The fork's tags are `v<upstream>+fork.N` (git accepts `+`).
- **Workflows:** reuse `release.yml` / `build-deb.yml`. Add a smoke-test job: `docker run ubuntu:26.04`, `apt install ./lazyspotify_*.deb`, run `lazyspotify --version` and `lazyspotify doctor --no-network` (doctor's ✗ for client ID / daemon login is expected; the job asserts doctor runs and the daemon check passes). Jobs that push to AUR, Homebrew, RPM repos or the site are gated with `if: github.repository == 'dubeyKartikay/lazyspotify'`.
- **`Recommends: cava`** added to `debian/control` if not already present.

## Testing Decisions

- Tests assert outputs a user or caller sees, not internals.
- **E1 seam: `core/cache` package tests** against `internal/testkit/fakewebapi`, counting requests: second load within TTL → 0 Web API calls; past TTL → cached page returned and exactly one background call; changed `snapshot_id` → page dropped; corrupt file → refetch; `Clear` and `Invalidate` empty the right entries. **App harness test** for the cursor staying on the same URI after a refreshed page arrives (golden before/after). The ROADMAP "done when" (second launch, 0 calls in TTL) is one harness test with `newHarnessIn` reusing the state dir.
- **E2 seam: `core/doctor` package tests** with a fake environment: each check's ok/warn/fail line and hint (golden of the full report), exit code. **App harness tests:** startup status text at 0 s and after 20 s using the fake clock; daemon death (force via `newHarnessWith` setup) → crash view golden with 20 stderr lines; `r` → restart requested and readiness wait shown; `q` quits.
- **E3:** the smoke-test job is the test. Locally, `make build` + `go test ./...` pass; the workflow is checked with `act` or a dry-run tag on the fork before announcing.
- Prior art: `spotify/client_test.go` (fakewebapi), `core/state` tests, `core/history` / `core/session` fake-clock tests, `core/daemon` tests.

## Out of Scope

- Caching playlist track lists or search results.
- Moving saved tracks / playlists from the Web API to daemon endpoints (would remove quota use entirely; worth a later lane).
- An apt repository, PPA, Snap or Flatpak.
- RPM, AUR, Homebrew and site releases for the fork.
- macOS checks in `doctor`.

## Further Notes

- E3's pin must include lane G's daemon endpoints if G has landed; tag the daemon after G merges.
- The daemon's `metadata.enabled` stays off; nothing here depends on it.
