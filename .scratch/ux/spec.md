# UX (lane D)

Status: ready-for-agent

Not grilled (user away); behaviour follows ROADMAP "D" with the calls logged in
`.scratch/DECISIONS.md`.

## Behaviour

### D1 Redraw
`ctrl+l` clears and repaints the screen (`tea.ClearScreen`), in every app state. Listed in full help.

### D2 Wide-char safe rendering
Every truncate/pad path (`medialist`, `displayscreen`, `mediapanel/view.go`, cassette title,
Recent rows) goes through one `textutil.Truncate(s, cells)` / `textutil.Pad` using display
width (`clipperhouse/displaywidth`, already a dependency). ZWJ emoji, CJK, combining marks never
overflow or get split mid-grapheme. Ellipsis `…` when cut.

### D3 Filter current list
`f` (media panel open, list focused, not in search input) opens a filter input above the list.
Typing narrows the loaded rows client-side (case-insensitive; subsequence match, substring
matches ranked first). `enter` acts on the selected filtered row as usual and keeps the filter;
`esc` clears the filter and restores the full list with the cursor on the same item if present.
Before filtering, if the list has more pages and ≤ 500 items total, fetch the remaining pages
first (status `Loading all…`). Never calls Spotify search. Does not apply to the Recent panel's
`R` behaviour (filter still works on Recent rows).

### D4 Lyrics
`y` (media panel closed) toggles a lyrics pane below the player controls, also in zen mode.
Source LRCLIB `GET https://lrclib.net/api/get?track_name=&artist_name=&album_name=&duration=`
(seconds). Synced LRC: current line highlighted and kept centred, follows position/seek. Plain
lyrics: shown from the top, `ctrl+u`/`ctrl+d` scroll them while the pane is shown and the
panel is closed. Not found / network error: dim `no lyrics`. Results (including not-found) cached via
`core/state` `lyrics/` keyed by track URI. Pane height = free rows (hidden if < 3). The on/off
choice persists (`lyrics.json`). Config `lyrics.enabled` (default true), `lyrics.provider`
(`lrclib`; a small Go interface so another provider can be added). User-Agent
`lazyspotify (https://github.com/dubeyKartikay/lazyspotify)`.

### D5 Track-change hooks
Config `hooks.on_track_change: ["notify-send", "{title}", "{artist}"]` (argv, placeholders
`{title} {artist} {album} {uri}`), env `LS_TITLE LS_ARTIST LS_ALBUM LS_URI`. Runs async on each
`metadata` event whose track URI differs from the last, 2 s timeout, errors logged. Also writes
`$XDG_RUNTIME_DIR/lazyspotify/now-playing.json` (`title, artist, album, uri, duration_ms,
playing`) on metadata and play/pause; skipped if XDG_RUNTIME_DIR is unset. Atomic write.

### D6 Themes
Hardcoded colours in `player`, `medialist`, `displayscreen`, `mediapanel`, overlay and app help go
into a `theme` struct (package `ui/v1/theme`). Config `theme.name: default|gruvbox|mono` plus
per-key overrides `theme.colors.<key>: "#rrggbb"`. `default` must render byte-identical to today
(goldens unchanged). No alternate cassette art.

## Tickets

| # | Ticket | Blocked by | Model |
|---|---|---|---|
| 01 | `ctrl+l` redraw (+ bind `f`, `y`) | — | Sonnet medium |
| 02 | `core/textutil` + route all truncation | — | Sonnet medium |
| 03 | `f` filter | 01 | Sonnet medium |
| 04 | lyrics | 01 | Sonnet high |
| 05 | track-change hooks + now-playing.json | — | Sonnet medium |
| 06 | themes | 02, lane C merged | Sonnet medium |
