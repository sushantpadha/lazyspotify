# E03: Startup connecting status and daemon crash screen

Status: ready-for-agent
Branch: t/e03-startup-crash
Blocked by: None (can start immediately)

## What to build

Spec E2, stories 24–29. While waiting for the daemon, the start screen shows "Connecting to Spotify… Ns" (driven by `ticker.TickMsg` with an injectable clock), and after 20 s adds the `lazyspotify doctor` hint. `core/daemon` keeps the last 20 stderr lines (today: last line). A daemon exit no longer quits: a crash view shows the lines, the doctor hint and `r restart · q quit`; `r` uses the existing restart and returns to the readiness wait. Other fatal errors keep today's behaviour.

## Acceptance criteria

- [ ] Fake-clock harness test: status text at 0 s and hint at ≥ 20 s.
- [ ] Forced daemon death (`newHarnessWith`) → crash view golden with 20 stderr lines.
- [ ] `r` triggers restart and shows the readiness wait; `q` quits.
- [ ] `core/daemon` test for the 20-line bounded tail.
- [ ] Tests at the A0 harness / package seam named in the spec's Testing Decisions.
- [ ] `make build`, `go vet ./...`, `go test -race ./...` pass.
