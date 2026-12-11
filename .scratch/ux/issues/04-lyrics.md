# 04 Lyrics `y`

Status: ready-for-agent
Branch: t/d04-lyrics
Blocked by: 01

## What
Spec "D4". Packages: `core/lyrics` (Provider interface, LRCLIB client with injectable base URL
and http.Client, LRC parser, cache via `core/state`), `ui/v1/lyrics` (pane view: given lines +
position → rendered rows). App wiring: fetch on `metadata` when enabled and visible (or always
when enabled, cheap with cache); position from the app's song position (advanced by ticks /
seek events — no wall clock). Config keys `lyrics.enabled`, `lyrics.provider`.

## Done when
- LRC parser tests (multiple timestamps per line, offsets, blank lines, `[mm:ss.xx]` and `[mm:ss]`).
- httptest LRCLIB: found synced, found plain only, 404 → "no lyrics" cached (second call no request).
- Harness golden: fixture LRC at position 42 s highlights the right line.
- Toggle persists across harness restart.
- `make build`, `go vet ./...`, `go test -race ./...` pass.
