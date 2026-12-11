# 06 Output picker `o`

Status: ready-for-agent
Branch: t/c06-output
Blocked by: 02

## What
Spec "C5". Package `core/output`: list devices for the active backend through an injectable
command runner (pulse: `pactl list short sinks` → name column; alsa: `aplay -L` lines that don't
start with whitespace, skip `null`), with `System default` first. `o` (panel closed) opens the
overlay with `●` on the current device; `enter` → `POST /player/output {device}` (empty string =
default), persist in `core/state` `output.json`, notice `Output: <device>`. On player ready,
re-apply a saved non-default device; errors only logged.

## Done when
- Parser tests for both command outputs (fixtures).
- Harness test: picker rows (golden), select sends request and persists; restart re-applies.
- `make build`, `go vet ./...`, `go test -race ./...` pass.
