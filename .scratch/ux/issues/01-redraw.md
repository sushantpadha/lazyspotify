# 01 Redraw `ctrl+l` + key bindings

Status: ready-for-agent
Branch: t/d01-redraw
Blocked by: —

## What
Spec "D1". Add bindings in `ui/v1/common/keys.go`: `ctrl+l` redraw, `f` filter, `y` lyrics (bound
only for `f`/`y`). `ctrl+l` handled in `handleShellInput` (works in every state) → `tea.ClearScreen`.
Full help lists it.

## Done when
- Harness test: `ctrl+l` returns a cmd that yields the clear-screen msg (or equivalent check).
- `make build`, `go vet ./...`, `go test -race ./...` pass.
