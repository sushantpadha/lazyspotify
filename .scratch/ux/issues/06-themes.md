# 06 Themes

Status: resolved
Branch: t/d06-themes
Blocked by: 02, lane C merged into main and main merged into lane/ux

## What
Spec "D6". Package `ui/v1/theme` with a `Theme` struct of named colours, built-ins
`default` (exactly today's colours), `gruvbox`, `mono`; config `theme.name` + `theme.colors.<key>`
overrides (hex). Replace hardcoded colours across ui/v1 (including lane C's overlay).

## Done when
- All existing goldens unchanged with `default`.
- One golden each for `gruvbox` and `mono` at 120x40.
- Config tests: unknown theme name → default + log; bad hex override ignored.
- `make build`, `go vet ./...`, `go test -race ./...` pass.

## Comments

Done on t/d06-themes. `ui/v1/theme` (`Theme`, `Default/Gruvbox/Mono`, `Builtin`, `FromConfig`, `Current`);
config in `core/utils/theme_config.go`.

Colour keys (`theme.colors.<key>`), each mapping one of today's ANSI colours in `default`:
`muted` (BrightBlack), `text` (White), `bright` (BrightWhite), `accent` (BrightCyan),
`accent_dim` (Cyan), `title` (BrightYellow), `tape` (Yellow), `ok` (BrightGreen),
`error` (BrightRed), `link` (BrightBlue), `reel` (BrightMagenta), `label_bg` (Black),
`visualizer` (Green).

```yaml
theme:
  name: gruvbox          # default | gruvbox | mono
  colors:
    accent: "#8ec07c"
```

Judgment calls:
- Existing goldens strip ANSI, so they can't catch a colour drift. Added raw-ANSI goldens
  `theme_default_{main,panel,overlay,visualizer,lyrics}_120x40.ansi` generated *before* the
  refactor; they still pass, so `default` is byte-identical. New goldens:
  `theme_{gruvbox,mono}_main_120x40.ansi`.
- One key per original ANSI colour, so `default` is a 1:1 swap with no merged roles.
- Unknown name / bad hex: recorded as config warnings in `utils` (it loads before the logger)
  and logged at Warn by the logger's init. Names and keys are case-insensitive.
- `theme.Current()` rebuilds from `utils.GetConfig()` per call (cheap) so `SetConfig` in tests
  takes effect; overlay/lyrics package-level styles became functions for the same reason.
- Bubbles' own default styles (help bar greys, list chrome) are not themed: changing them would
  alter `default` output. Unknown override keys are ignored silently.
