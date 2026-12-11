# F02: Minimal cassette, panel width, themed chrome, Q overlay markers

Status: ready-for-agent
Branch: t/f02-visual-options
Blocked by: settings/01

## What to build

Spec stories 14–17, 42–44. Two new menu rows: cassette style (classic / minimal: reel strip with spinning spokes, title, progress, ~3 rows) and side panel width (narrow 30 % / medium 40 % / wide 50 %, default medium = today). New config keys `ui.cassette`, `ui.panel_width` with warnings on bad values. Bubbles' help bar and list chrome take theme colours in gruvbox and mono; `default` stays byte-identical. The `Q` overlay prefixes queued rows with `+` and shows a non-selectable divider "Up next from <context>" that doesn't shift daemon indices.

## Acceptance criteria

- [ ] View goldens: minimal cassette; each panel width at 80×24 and 160×48.
- [ ] `theme_*.ansi.golden` for gruvbox/mono chrome; existing default ANSI goldens unchanged.
- [ ] `Q` overlay golden with marker + divider; remove/skip on a row below the divider sends the right daemon index.
- [ ] Bad `ui.*` values warn via `utils.ConfigWarnings()` and fall back.
- [ ] Tests at the A0 harness / package seam named in the spec's Testing Decisions.
- [ ] `make build`, `go vet ./...`, `go test -race ./...` pass.
