# 05 Track-change hooks + now-playing.json

Status: ready-for-agent
Branch: t/d05-hooks
Blocked by: —

## What
Spec "D5". Package `core/hooks`: placeholder expansion in argv, env vars, async run with 2 s
timeout (process group killed on timeout), errors logged; `now-playing.json` atomic write under
`$XDG_RUNTIME_DIR/lazyspotify/`. App wiring on `metadata` / play / pause events (thin).
Config `hooks.on_track_change` ([]string).

## Done when
- Test hook script in `testdata` writes argv + env to a temp file; test asserts it.
- Same URI twice → runs once. Timeout kills a sleeping hook.
- now-playing.json contents asserted (XDG_RUNTIME_DIR pointed at a temp dir via t.Setenv in the
  package test; app harness may skip it).
- `make build`, `go vet ./...`, `go test -race ./...` pass.
