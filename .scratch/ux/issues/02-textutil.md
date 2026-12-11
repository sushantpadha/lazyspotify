# 02 Wide-char safe truncation

Status: resolved
Branch: t/d02-textutil
Blocked by: —

## What
Spec "D2". New package `core/textutil` (`Width`, `Truncate(s, cells)` with `…`, `PadRight`),
grapheme-aware via `clipperhouse/displaywidth` (+ its grapheme iterator; check go.mod for
`clipperhouse/uax29`). Find every truncation/padding/width path in `ui/v1` (grep `len(`, `[]rune`,
`runewidth`, `lipgloss.Width`, `Truncate`) and route through it. Keep goldens unchanged for ASCII.

## Done when
- Table tests: 🎵, 👨‍👩‍👧, 日本語, `é` (precomposed and combining), mixed; never exceeds `cells`, never splits a grapheme.
- Harness golden at 80x24 with emoji/CJK song + list rows: no line wider than 80 cells (assert in test).
- `make build`, `go vet ./...`, `go test -race ./...` pass.

## Comments

API (`core/textutil`, wraps `charmbracelet/x/ansi`, which measures by `clipperhouse/displaywidth` graphemes and is ANSI-safe):
- `Width(s) int`
- `Truncate(s, cells) string` (never wider than `cells`, never splits a grapheme, ends with `…` when cut)
- `PadRight(s, cells) string`

Call sites changed: `ui/v1/displayscreen/update.go` (scrollText/scrollSpan widths), `ui/v1/displayscreen/view.go` (overflow check). The list rows (bubbles default delegate) and the marquee `ansi.Cut` already use the same grapheme-aware width, so they needed no change; `ui/v1/app/widechar_test.go` proves it at 80x24 (player and Recent list, no line > 80 cells). No golden changed.
