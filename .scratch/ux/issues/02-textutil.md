# 02 Wide-char safe truncation

Status: ready-for-agent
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
