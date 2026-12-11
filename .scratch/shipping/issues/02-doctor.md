# E02: lazyspotify doctor

Status: ready-for-agent
Branch: t/e02-doctor
Blocked by: None (can start immediately)

## What to build

Spec E2, stories 14–23. New `core/doctor` with seven checks (client ID, token store readable, daemon binary resolves + `--version`, daemon port free or ours, audio backend reachable best-effort, `cava` present as a warning, Secret Service on D-Bus when the keyring store is used), reusing the app's own config and resolution logic. External probes go through an injectable environment. `lazyspotify doctor` prints `✓`/`!`/`✗` lines with fix hints and exits 1 on any failure; `--no-network` accepted (smoke-test contract).

## Acceptance criteria

- [ ] Golden of the full report for an all-ok fake env and for each failing check.
- [ ] Exit code 1 on any ✗, 0 with only warnings.
- [ ] Runs without a client ID or a running daemon and still reports every check.
- [ ] `doctor` listed in CLI usage.
- [ ] Tests at the A0 harness / package seam named in the spec's Testing Decisions.
- [ ] `make build`, `go vet ./...`, `go test -race ./...` pass.
