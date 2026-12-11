# 08 Theme review fixes (D06)

Status: resolved
Branch: t/d08-theme-fixes

From `/code-review medium` of the themes commit. Hard rule: with `theme.name: default` every
existing golden, including `theme_*.ansi.golden`, stays byte-identical.

1. `ui/v1/medialist/model.go:~54`: bubbles list Title keeps hardcoded purple bg (`62`) + light fg
   in every theme. Take title bg/fg from the theme; `default` maps to the same `62`/existing fg.
   Add theme keys if needed (document them).
2. `core/utils/theme_config.go:~46`: unknown `theme.colors.*` keys are ignored silently. Warn via
   `utils.ConfigWarnings()` like bad names/hex do.
3. + 4. `theme.Current()` rebuilds the theme on every call (dozens per frame), and some components
   copy colours at construction while others read per render. Cache the resolved theme; invalidate
   it when `utils.SetConfig` is called (test seam) so tests still switch themes. Keep reads cheap.
5. + 9. For non-default themes only: theme the help bar (key/desc colours → muted/text), the
   textinput prompt/cursor/placeholder (search, filter, auth paste), and the media panel border
   (`BorderForeground` muted). `default` keeps bubbles' / terminal defaults (identical output).
6. Bad hex warning when the value is empty or YAML dropped it: say to quote it, e.g.
   `theme.colors.accent: quote hex colours, e.g. "#8ec07c" (an unquoted # starts a YAML comment)`.

Not fixing (accepted, logged): env-var overrides for `theme.colors.*`; mono's Error colour equals
Title/Accent (mono is greyscale by design).

Done when: tests for 1 (gruvbox/mono list title not purple), 2, 3 (Current() returns cached value,
SetConfig invalidates), 5/9 (gruvbox ANSI golden shows themed help/border), 6; all existing goldens
unchanged; `make build`, `go vet ./...`, `go test -race ./...` pass.
