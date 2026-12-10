# 01 Config keys, test seam, key bindings

Status: resolved
Branch: t/b01-config-and-keys

## What
- `core/utils/app_config.go`: add `history.enabled` (true), `history.max_entries` (500),
  `session.resume` (true), `visualizer.enabled` (true), `visualizer.fps` (20, clamp 1–30), with
  defaults in the default config file content and viper defaults.
- A test seam: e.g. `utils.SetConfig(cfg) (restore func())` (restores on cleanup) or equivalent, so any
  package's tests can run with a chosen config and never read the user's config file.
- `ui/v1/common/keys.go`: bindings `R` "recent: tracks/contexts" and `v` "visualizer". Bound only,
  no behaviour yet. Add `R` to the key table in `CLAUDE.md` (feature B1).

## Done when
- Config round-trip test: defaults present; user file overrides read; fps clamped.
- Seam test: a test sets `history.max_entries=3` and `GetConfig()` returns it; after the test, the
  previous config is back.
- `make build`, `go vet ./...`, `go test ./...` pass.
