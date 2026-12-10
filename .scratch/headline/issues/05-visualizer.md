# 05 Visualizer

Status: ready-for-agent
Branch: t/b05-visualizer
Blocked by: 01

## What
New package `ui/v1/visualizer` per spec "B3" and "Technical decisions".
- Find `cava` on PATH; generate a config file in a temp/state dir; run it in its own process group;
  parse raw ascii lines (`;`-separated values 0–8) → `[]int` → frame `tea.Msg`.
- Render 2 rows of `▁▂▃▄▅▆▇█` (two rows = 16 levels) above the help line, also in zen mode; hide if
  terminal height is too small (pick a sensible threshold, e.g. < 20 rows).
- `v` toggles; choice persisted in `core/state` (`visualizer.json`). Default on when cava is found.
  `visualizer.enabled: false` disables entirely. Missing cava: off, one log line, help text hint.
- Paused: keep last frame, ignore new frames. Resize: restart cava with new bar count, debounced.
- Quit kills the process group. Also kill on SIGTERM/SIGINT path the app already uses.

## Done when
- Fake `cava` script in `testdata` (prints fixed frames) drives a golden snapshot at 120x40.
- Toggle off/on persists across a harness restart.
- Missing cava → no strip, help hint present.
- Linux-only integration test (skip elsewhere): after shutdown no child process of the fake cava
  remains (check by PID/pgid).
- `make build`, `go vet ./...`, `go test -race ./...` pass.
