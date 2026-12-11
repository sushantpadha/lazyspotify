# Decisions taken while you were away (lanes C + D)

Ordered most doubtful / most worth your feedback first. Each line: the decision, then why.
Anything you disagree with is cheap to change unless marked "hard to reverse".

## High: please check these

1. **Lanes C and D are merged into `main`** (C in session 2; D only in session 3, in the cloud, despite
   what this line first said), instead of waiting for your
   "merge X". You asked for a finished product while away. Nothing is pushed. To undo:
   `git reset --hard df4bdc1` on `main` (the pre-session commit; the lane branches are kept).
2. **Daemon change lives on a local branch `lazyspotify-queue` in `../go-librespot`, unpushed.**
   `packaging/release-manifest.yaml` still pins `d54890c`, so a packaged build would lack the
   queue endpoints. Pushing the daemon branch and bumping the pin is left to you.
3. **Lyrics pane placement (D4)**: `y` shows lyrics below the player controls (the empty area
   under the transport buttons, above the visualizer). `y` works only with the media panel
   closed, but the pane stays visible when the panel opens. Hidden when fewer than 3 rows are
   free (so at 80x24 only in zen mode). Synced lyrics keep the
   current line centred and highlighted. Backlog said "in the info viewport", but that only
   exists while browsing; lyrics belong with the player.
4. **Lyrics call an external service (lrclib.net)** with track/artist/album/duration. On by
   default (`lyrics.enabled: true`). Privacy-minded users may want it off by default.
5. **Themes (D6) shipped without the alternate "minimal" cassette art.** Only colour themes
   `default | gruvbox | mono`. The art variant is large and was marked optional.
6. **Key scope**: `a`, `L`, `+` act on the selected row while the media panel is open; `L`, `+`
   act on the playing track when it is closed. `r` and `o` work only with the panel closed (like
   shuffle `s`). `Q` works in both. `f` (filter) works only in the media panel.
7. **Queue jump (`enter` in the queue overlay)** uses a new daemon endpoint rather than repeated
   `next`, so it is one request and does not flicker through tracks.

## Medium

8. Grill round 1 for lane C: accepted all 9 recommendations as written in the old handoff
   (queue cap 100, overlay shows next 20 from context, `x` removes user-added only, queue not
   persisted, `⟳`/`⟳1` indicator, ♥ for the playing track only, editable playlists only in the
   `+` picker with ✓ and a y/n duplicate prompt, `o` applies immediately and persists).
9. Audio backend default: `pulseaudio` when `pactl info` succeeds, else `alsa`; config
   `librespot.daemon.audio_backend` overrides. On PipeWire systems `pactl` works via
   pipewire-pulse, so most Ubuntu desktops get pulse.
10. Lane D was never grilled. Behaviour follows the backlog text; D3 filter is a plain
    case-insensitive substring/subsequence match (fuzzy), no new dependency.
11. Track-change hooks (D5): argv only, never a shell string; runs on each `metadata` event
    with a new track URI; 2 s timeout. `now-playing.json` written even with no hooks configured.
12. One shared overlay/picker component (`ui/v1/overlay`) used by the queue, playlist picker and
    output picker, built first in lane C.

## Low

13. Lanes C and D built in parallel on `lane/playback-library` and `lane/ux`; D merged `main`
    after C landed and resolved conflicts there.
14. Models: daemon queue ticket on Opus/high; queue app ticket and lyrics on Sonnet/high;
    the rest on Sonnet/medium.

## Issues found / open (filled in as work progresses)

(see bottom of this file)

### Issues log

- D03 filter: page fetch failing while "Loading all…" leaves the text stuck until esc; next/prev
  page while a filter is active changes the pager but not the rows. Queued for the lane D fix round.
- Pre-existing: `?` toggles help while typing in the search/filter input (handled at shell level).
  Queued for the lane D fix round. Side benefit landed with D03: typing `z`/`P` in search no
  longer toggles zen mode / the panel.
- D04 lyrics: cache keyed by track URI only, so switching `lyrics.provider` keeps old results.
  Accepted (one provider today). Lyrics queries use the first artist only (better LRCLIB matches).
- D02: the list rows were already grapheme-safe (bubbles delegate); D02 mostly adds one shared
  `core/textutil` API and an 80-column overflow regression test.
- C01 daemon: upcoming-track window is capped at 32 entries by the daemon (very long user queues
  aren't fully listed). Stale index/uri gives 409 and the app refetches. No websocket `queue`
  event; the app refetches after each action. The daemon agent also fixed `api-codegen.yml` so
  regenerating the API code works again (it was broken before this work).
- Lane D review: 9 findings + 3 queued, all fixed (t/d07-fixes). Notable: filter page fetches could
  land in the wrong list / duplicate rows; `f` on search results burned Web API search quota; app
  tests wrote the real now-playing.json; hook processes outlived the app.
- Lane C review: 11 findings. Fixing: daemon skip_to race could desync player and queue (HIGH);
  a failed output switch was reported as success and saved (client retried the 5xx); retried
  `add_tracks` could add a track up to 4 times; `a` said "Queued" with nothing playing;
  playlist ✓ marks could silently go missing (now asks before adding when unknown); daemon 204
  "no session" counted as success. Decision: lane C POSTs no longer retry on 5xx; the older
  transport calls (play/next/seek) keep their retry behaviour.
- Not fixed (accepted): daemon queue listing capped at 32 upcoming entries.

## Session 3 (cloud, 2026-12-11)

Most doubtful first.

1. **Pushed to a new branch `cloud/finish-lanes-c-d`, not to `main`.** You asked for push access;
   `main` on GitHub is untouched so you can review first and fast-forward.
2. **D06 themes merged without a `/code-review` pass** (time box). Listed as the next local step.
3. **Theme colour keys are one per old ANSI colour** (`muted, text, bright, accent, accent_dim, title,
   tape, ok, error, link, reel, label_bg, visualizer`) so `default` is a pure swap and renders
   byte-identical (checked with new raw-ANSI goldens). Less semantic than e.g. `border`/`selection`,
   but zero risk to `default`.
4. **Bubbles' help bar and list chrome are not themed** (stay grey in gruvbox/mono), again to keep
   `default` identical. Easy follow-up if you want it.
5. **Bad theme config warns, doesn't fail**: unknown name → default; bad hex dropped; unknown override
   keys ignored silently. Warnings are logged once the logger starts.
6. Cross-lane fix: `f` filter now blocks `a`/`L`/`+`/`Q` while typing (was queueing/liking).

## Session 4 (local)

- D06 review: 9 findings. Fixing 6 (list title stayed purple in every theme, silent unknown colour
  keys, theme rebuilt dozens of times per frame, help bar / inputs / panel border unthemed in
  non-default themes, unquoted-hex YAML hint). Not fixing: env-var colour overrides; mono shows
  errors in the same white as titles (greyscale by design). `default` stays byte-identical.

## Session 5 (local)

- Queue listing raised from 32 to 1024 queued tracks (user request; daemon `f2d2c0a`). Connect
  state pushed to Spotify keeps its 32-entry window; `/player/queue`, remove and skip_to use the
  snapshot's queued list when the queue overflows it. Context tracks are listed only while fewer
  than 32 tracks are queued. Queue size itself was never capped.
- Daemon fork created: `sushantpadha/go-librespot`, branch `lazyspotify-queue` pushed (remote
  `fork`). User rule: push only to the user's own clones/forks, never upstream. Merged lane
  branches kept for now ("clean up later").

### Grill (lanes F, G, E), all recommendations accepted unless noted

F: `,` opens a settings overlay; live apply; saved to `config.yml` (comments kept, YAML node edit);
rows = theme, lyrics (lrclib.net note), visualizer, cassette style, panel width, resume, history,
seek step, volume step, Clear cache (E1), Reset all (y/n). `v`/`y` stay, work with panel open, and
save like the menu. Lyrics default off; existing users keep their state. Minimal cassette = one reel
strip + title + progress. Panel width narrow/medium/wide 30/40/50 %. Bubbles chrome themed in
non-default themes only. `Q` overlay: `+` marker on queued rows and a divider. **User addition:**
`P` cycles closed → side → full screen; full screen hides the cassette, one-line now-playing bar,
**two columns** (user chose over one list): browser left, pinned target playlist right (`t` pins,
`tab` switches, `+` adds straight to it). Panel state + pin restored on restart (core/state).

G (new lane, user asked for all actions, separate from F): `c` create (private), `e` rename,
`x` remove (instant, no undo), `J`/`K` move, `D` delete/unfollow (y/n). Works wherever a
playlist's songs are listed; "Can't edit <name>" on non-editable; collaborative = editable.
Daemon endpoints first, not the Web API.

E: cache on by default, TTL 6 h, snapshot_id refetch, `cache clear` + menu row. Doctor: the 7
checks as listed. Startup "Connecting… Ns" + doctor hint at 20 s. Crash screen: last 20 stderr
lines, doctor hint, `r` restart. Releases: `v*` tag → `.deb` + GitHub Release on the fork,
`+fork.N`, no apt repo.

## Session 5 build notes

- E02 doctor: daemon has no `--version`; the daemon check only verifies the binary resolves and is
  executable. Audio check is a path probe (`/dev/snd`, pulse socket), warns when unsure.
- E03: the `r` restart re-creates the readiness poll; readiness msgs carry a generation so a
  cancelled old poll can't trigger the fatal quit. Crash view clips under ~26 rows (review item).
- F01: legacy "lyrics off" wins over an explicit `lyrics.enabled: true` (old generated configs
  always set it). `v` flips the setting even without cava.
- F02: side panel was a fixed 30 cols, so medium = 30; F03 sets narrow 22, wide = max(37, 50 %).
- E01: harness defaults `cache.enabled=false`; cache tests opt in. One `/me` call per launch remains
  (user-id scoping). lane/shipping contains F01 (merged in for the Clear cache row): land
  lane/settings first. `Invalidate(Playlists)` wiring is G02's job.
