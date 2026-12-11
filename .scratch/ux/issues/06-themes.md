# 06 Themes

Status: ready-for-agent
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
