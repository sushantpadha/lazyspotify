# Settings menu and full-screen view (lane F)

Status: ready-for-agent

Grilled 2026-12-11 (session 5, Q1–Q12, Q19–Q21, Q24). Decisions logged in `.scratch/DECISIONS.md`.

## Problem Statement

Every option lazyspotify has lives in `config.yml` or behind a single-letter hotkey. To change the
theme, turn lyrics off or try a narrower panel, the user has to find the YAML key, edit the file
and restart. Lyrics send track info to a third party and are on by default with no hint of that.
The cassette always takes about ten rows, so on smaller terminals the lists feel cramped, and
there is no roomy layout for library work such as building a playlist. The `Q` overlay lists a
queued song that is also in the playing context twice with nothing to tell the copies apart,
which looked like a bug in the playtest.

## Solution

An in-app settings overlay on `,` lists the user-facing options. Changes apply immediately and
are written back to `config.yml`, comments kept. Lyrics default to off and their row says what
is sent where. A minimal cassette style frees most of the player's rows. `P` now cycles
closed → side panel → full screen: full screen hides the cassette and shows two columns, the
normal browser on the left and a pinned target playlist on the right, with a one-line
now-playing bar at the bottom. The `Q` overlay marks queued rows and divides the queue from the
context. Bubbles' help bar and list chrome follow the gruvbox and mono themes.

## User Stories

1. As a user, I want to press `,` to open a settings overlay, so that I can change options without editing YAML.
2. As a user, I want `esc` to close the settings overlay, so that it behaves like the other overlays.
3. As a user, I want `j`/`k` (and arrows) to move between settings rows, so that navigation matches the rest of the app.
4. As a user, I want `enter`/`space` to toggle a boolean row, so that on/off settings take one key.
5. As a user, I want `h`/`l` (and left/right) to cycle a choice row (theme, cassette style, panel width) and to step a number row (seek step, volume step), so that every row type is changed in place.
6. As a user, I want each change to apply immediately, so that I can see the effect before closing the menu.
7. As a user, I want my changes saved to `config.yml`, so that they survive a restart and I can still edit the file by hand.
8. As a user who keeps comments in `config.yml`, I want them preserved when the menu saves, so that my notes aren't wiped.
9. As a user, I want to pick the theme (default / gruvbox / mono) from the menu, so that I can compare them live.
10. As a user, I want to turn lyrics on and off from the menu, with a note that it sends track, artist, album and duration to lrclib.net, so that I know what I'm opting into.
11. As a new user, I want lyrics off by default, so that nothing goes to a third party unless I choose it.
12. As an existing user who had lyrics on, I want them to stay on after upgrading, so that the default flip doesn't silently take a feature away.
13. As a user, I want to turn the visualizer on and off from the menu, so that I don't need to remember `v`.
14. As a user, I want to choose the cassette style (classic / minimal), so that I can trade the art for list space.
15. As a user on a small terminal, I want the minimal cassette to take about three rows (reel strip, title, progress), so that the lists get the rest.
16. As a user, I want the minimal cassette's reels to keep spinning while playing, so that it still feels alive.
17. As a user, I want to set the side panel width (narrow 30 % / medium 40 % / wide 50 %), so that the layout fits my terminal. Medium is today's width.
18. As a user, I want to toggle "resume last session on start" from the menu, so that I control startup behaviour.
19. As a user, I want to toggle listening history from the menu, so that I can stop history being recorded.
20. As a user, I want to set the seek step and volume step from the menu, so that the transport keys feel right.
21. As a user, I want a "Clear cache" entry in the menu, so that I can force fresh library data (lane E1; the row is added by E1 once the cache exists).
22. As a user, I want "Reset all to defaults" at the bottom with a y/n confirm, so that I can undo experiments safely.
23. As a user, I want `v` and `y` to keep working, so that my muscle memory still applies.
24. As a user, I want `v` and `y` to work with the media panel open too, so that they're not mysteriously dead half the time.
25. As a user, I want `v` and `y` changes remembered next launch, the same as a menu change, so that there is one behaviour everywhere.
26. As a user, I want keys typed into a text input (search, filter) never to open the menu, so that typing a comma in a search works.
27. As a user, I want config options that aren't in the menu (auth, ports, daemon command, hooks, log level) to stay file-only, so that the menu stays short and safe.
28. As a user, I want `P` to cycle closed → side panel → full screen → closed, so that one key reaches every layout.
29. As a user in full screen, I want the cassette hidden and a one-line now-playing bar (title · artist · progress · play state) at the bottom, so that the lists get the whole terminal but I still see what's playing.
30. As a user in full screen, I want space, `n`/`N`, seek and volume keys to keep working, so that playback control doesn't depend on layout.
31. As a user in full screen, I want the left column to be the same browser as the side panel (library tabs, search, opening albums/playlists, filter), so that nothing new needs learning.
32. As a user in full screen, I want list rows to show extra columns (album, duration, date added where known), so that the extra width is useful.
33. As a user in full screen, I want to press `t` on a playlist to pin it to the right column, so that I can build it while browsing.
34. As a user in full screen with nothing pinned, I want the right column to say "press `t` on a playlist to pin it", so that I discover the feature.
35. As a user in full screen, I want `tab` to switch focus between the left and right columns, so that I can scroll and act on the pinned playlist.
36. As a user in full screen with a playlist pinned, I want `+` on a song or album on the left to add it straight to the pinned playlist and show "Added to <name>", so that building a playlist takes one key per song.
37. As a user, I want `+` outside full screen (or with nothing pinned) to keep today's playlist picker, so that nothing regresses.
38. As a user, I want `t` on a playlist I can't edit to say "Can't edit <name>", so that I don't pin a dead target.
39. As a user, I want the pinned playlist's song list to refresh after I add to it, so that I see the result.
40. As a user, I want the app to reopen in the panel state I left (closed / side / full) and with the same pinned playlist, so that my workspace survives a restart.
41. As a user in zen mode, I want zen to keep hiding everything except the player, so that `z` keeps its meaning.
42. As a user, I want queued rows in the `Q` overlay marked with `+`, and a divider between "Queued" and "Up next from <context>", so that a queued copy of a context song is obviously the queue.
43. As a user of gruvbox or mono, I want the help bar and list chrome themed, so that grey bubbles defaults don't break the palette.
44. As a user of the default theme, I want it to look exactly as before, so that nothing changes for people who never touch themes.
45. As a user, I want the full help (`?`) to list `,` and the new `P`/`t`/`tab` behaviour, so that features are discoverable.

## Implementation Decisions

- **New package `core/settings`.** Owns the list of exposed settings and writing them back. Each setting has a config key path, a kind (bool / choice / int step), its choices or step bounds, a default and a display label with optional note. It exposes: the current values (from the loaded `AppConfig`), `Set(key, value)` that updates the in-memory config via `utils.SetConfig`-style replacement and persists, and `ResetAll()`.
- **Write-back edits the YAML node tree**, not viper. Parse `config.yml` with `go.yaml.in/yaml/v3` (already a dependency) into a `yaml.Node`, set or create only the touched key paths, re-encode. Comments and key order survive; untouched keys are byte-identical in meaning. Viper's `WriteConfig` drops comments and writes every default, so it is not used. Writes are atomic (temp file + rename). A write failure surfaces as a status message and the in-memory change still applies.
- **Settings live in `config.yml`, not `core/state`.** Exception (Q24): panel state (closed/side/full) and the pinned playlist URI are view state and go through `core/state` like other on-disk state.
- **`v` / `y` persistence moves to `config.yml`.** Today the lyrics on/off choice persists in a `core/state` file (`lyrics.json`, D4) and the visualizer one in `visualizer.json` (B3). Both hotkeys now call the same `core/settings` setter as the menu. Migration: on first start after upgrade, if a legacy state file exists and the config key is absent from `config.yml`, write the state file's value into `config.yml` and stop reading the state file. This is also what keeps lyrics on for existing users (story 12).
- **Lyrics default flips** to `false` in the defaults table. The generated default `config.yml` for new installs does not set it.
- **New config keys:** `ui.cassette` (`classic` | `minimal`, default `classic`), `ui.panel_width` (`narrow` | `medium` | `wide`, default `medium`). Unknown values warn through `utils.ConfigWarnings()` and fall back to the default, matching theme handling.
- **Exposed settings (Q4):** `theme.name`, `lyrics.enabled`, `visualizer.enabled`, `ui.cassette`, `ui.panel_width`, `session.resume`, `history.enabled`, `librespot.seek-step-ms`, `librespot.volume-step`. Clear cache is an action row added by E1. Reset all is an action row with y/n confirm; it removes the exposed keys from `config.yml` (falling back to defaults) rather than writing default values, so future default changes still reach the user.
- **Live apply.** Each setting change emits one app message; the app rebuilds the theme, toggles the panes, re-lays out widths, and updates the player's step config. No restart-only settings exist today; the row model supports a "(restart)" suffix for later.
- **Settings overlay** is a new UI package rendered with the existing `ui/v1/overlay` helper, like the `Q` queue overlay. While open it captures keys; `esc` closes. It must not open while a text input is focused: `,` is checked against `textInputFocused()`.
- **Key allocation:** `,` opens settings (F). `t` pins a target playlist (F). `tab` already switches focus and gains the full-screen column meaning. Add both to the key table in `CLAUDE.md`.
- **Panel state machine.** `P` cycles `closed → side → full → closed`. One small type in a non-hot package; the hot files only route the key and ask it for the layout.
- **Full-screen view** is a new UI package. It composes the existing media panel (left, at full height and wider) and a second list for the pinned playlist (right), plus a one-line now-playing bar built from the player model's state. Columns split 60/40. Extra row columns (album, duration, date added) come from data the list items already carry; a column whose data is absent is omitted, not fetched.
- **Pinned playlist** loads its tracks through the same daemon call the side panel uses for playlist tracks (`/context/tracks` via the player). Editability comes from the daemon's library playlist listing (`can_edit`). `+` with a pinned target calls the existing lane C add-to-playlist path with that playlist, skipping the picker; the C4 duplicate check (ask when unknown) still applies. After a successful add the right column refetches.
- **Minimal cassette** is a second render path in the player view: one reel strip line (`◉ ━━━━━━━━ ◉` with the existing spoke animation on the reels), the title line, the progress line. Selected by `ui.cassette`. Panel-width percentages apply to the side panel only.
- **`v`/`y` with panel open.** In side view, the lyrics/visualizer pane renders below the player in the left area as it does with the panel closed; if fewer than 3 rows remain it is hidden (existing rule). In full view neither pane shows (no cassette area); the toggle still changes the setting.
- **`Q` overlay marking.** Rows with provider `queue` get a `+` prefix; a dim divider row separates the queued block from the context block ("Up next from <context name>"). The divider is not selectable and does not shift the daemon item indices used for remove/skip.
- **Theming bubbles chrome.** The help bar and list chrome (title bar, pagination dots, status) take colours from the active theme only for non-default themes; `default` keeps bubbles' own styles so its raw-ANSI goldens stay byte-identical.
- **Hot files** (`model.go`, `update.go`, `view.go`, `keys.go`, `mediapanel/model.go`) only get wiring lines. All logic goes in the new packages.

## Testing Decisions

- Good tests drive the app through its public seam and assert what the user sees or what reaches disk/daemon, never internal fields.
- **Seam: the A0 app harness** (`newHarness`, `h.Key`, `h.View`, `assertGolden`, fake daemon). Covers: opening/closing the menu, every row kind changing value, live re-render (theme swap golden, cassette style golden, panel width golden), `,` ignored while typing in search/filter, `P` cycle goldens for all three states at 80×24 and 160×48, pin + `+` sending the right add-tracks request to the fake daemon with no picker, "Can't edit" message, `Q` overlay marker/divider golden, `v`/`y` with panel open.
- **Seam: `core/settings` package tests** with a temp config dir: write-back preserves comments and unrelated keys (golden of the resulting YAML), creates missing parent maps, atomic write, reset removes keys, legacy `lyrics.json` migration both ways (state file on → config on; no state file → default off).
- Restart behaviour uses `newHarnessIn` to reuse a state dir: panel state and pinned playlist restored.
- Colour: new `theme_*.ansi.golden` for gruvbox/mono help bar and list chrome; existing default ANSI goldens must not change.
- Prior art: `ui/v1/app/queue_test.go` (overlay), theme ANSI goldens from D6, `core/state` tests, lane D filter tests for typing-guard cases.

## Out of Scope

- Playlist create / rename / remove / reorder / delete (lane G). F only pins and adds.
- Exposing auth, ports, daemon command, hooks or log level in the menu.
- A public/private toggle, per-row reset, or search inside the menu.
- Theme colour overrides from env vars; mono error colour.
- Two-column layout outside full screen.

## Further Notes

- `,` must be added to `textInputFocused()` checks the same way lane C keys were after the lane D filter bug.
- Lane E1 adds the "Clear cache" row through `core/settings`' action-row hook; if E1 lands first it leaves a ticket note, not a dangling row.
- Lane G builds its keys on top of the full-screen right column and the pinned target.
