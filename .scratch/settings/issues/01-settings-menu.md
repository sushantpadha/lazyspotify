# F01: Settings menu with live apply and config write-back

Status: ready-for-agent
Branch: t/f01-settings-menu
Blocked by: None (can start immediately)

## What to build

Spec `.scratch/settings/spec.md`, stories 1–13, 18–20, 22–27. Pressing `,` opens a settings overlay listing theme, lyrics (with the lrclib.net note), visualizer, resume last session, listening history, seek step and volume step. Changes apply live and are written back to `config.yml` with comments and key order preserved (YAML node edit, atomic write). "Reset all to defaults" with y/n removes the exposed keys. Lyrics default flips to off; legacy `lyrics.json` / `visualizer.json` values migrate into `config.yml` once. `v` and `y` call the same setter (saved) and work with the media panel open. The row model and an action-row hook (for E01's "Clear cache") live in a new `core/settings` package; hot files get wiring only.

## Acceptance criteria

- [ ] `,` opens / `esc` closes the overlay; `,` typed in search or filter does not open it.
- [ ] Bool, choice and number rows change value with the spec's keys and the app re-renders immediately (theme swap golden).
- [ ] Saving keeps comments and unrelated keys in `config.yml` (golden of resulting YAML); missing parent maps created.
- [ ] Reset all asks y/n and removes the exposed keys.
- [ ] New install: lyrics off. Existing `lyrics.json` on + no config key → config gets `lyrics.enabled: true`.
- [ ] `v`/`y` persist via `config.yml` and work with the panel open (pane hidden if < 3 rows).
- [ ] `,` added to the key table and full help.
- [ ] Tests at the A0 harness / package seam named in the spec's Testing Decisions.
- [ ] `make build`, `go vet ./...`, `go test -race ./...` pass.
