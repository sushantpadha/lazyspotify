# 07 Review fixes (lane D)

Status: resolved
Branch: t/d07-fixes
Blocked by: 01-05

Findings from the lane D review (`main...lane/ux`) plus issues queued during the build.
Fix all of them; each with a regression test where practical.

1. Filter fetch-all pages are not tied to the list/run that requested them (`ui/v1/mediapanel/update.go:~196`,
   `ui/v1/medialist/filter.go:~106`): `esc` then `f` again → duplicate rows; `enter` (opening a
   playlist) during "Loading all…" → pages go to the new list, old list's `loading` stuck forever.
   Fix: generation token on the request + list identity; drop mismatches; clear `loading` on mismatch / when the list is left.
2. While loading, typing doesn't filter and `enter` acts on the unfiltered row. Filter what's in `src` so far.
3. Filter line overflows the panel: loading suffix added on top of full input width; blurred
   `"Filter: "+value` never truncated. Use `textutil.Truncate`.
4. Full load must not run for search result lists (`request.Query != ""`) — spec says filter never
   calls Spotify search. Also keep the fully-loaded `src` after `esc` for the same request so `esc`,`f` doesn't refetch.
5. App harness must isolate `XDG_RUNTIME_DIR` (temp dir) and set `cfg.Hooks.OnTrackChange = nil`
   (tests currently write the real now-playing.json and could run user hooks).
6. `esc` should reselect the item highlighted in the filtered view (fallback: the pre-filter item).
7. Match: subsequence on Name only; Desc only by substring.
8. Hook argv: values starting with `-` can become options. Document `--` before placeholders in the
   README/config example (e.g. `["notify-send", "--", "{title}", "{artist}"]`). No value mangling.
9. Hook processes outlive the app: track running process groups in `Runner`, `Close()` kills them; call on app shutdown.
10. (queued) Filter page fetch error while "Loading all…" leaves the text stuck: clear loading and show the loaded rows on `mediaLoadErrMsg` for an Accumulate request.
11. (queued) next/prev page while a filter is active changes the pager but not the rows: ignore page keys while a filter is active.
12. (queued, pre-existing) `?` toggles help while typing in a text input (search/filter). Skip the help toggle when a text input has focus (mediacenter already has `TypingActive`).
