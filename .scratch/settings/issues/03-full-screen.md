# F03: Full-screen two-column workspace on P

Status: ready-for-agent
Branch: t/f03-full-screen
Blocked by: settings/02

## What to build

Spec stories 28–41, 45. `P` cycles closed → side panel → full screen → closed. Full screen hides the cassette: left column is the normal browser (wider, extra album/duration/date-added columns when data exists), right column is a pinned target playlist, bottom is a one-line now-playing bar. `t` on an editable playlist pins it ("Can't edit <name>" otherwise); `tab` switches column focus; `+` on a song/album on the left adds straight to the pinned playlist via the lane C add path (duplicate check kept) and refetches the right column. Without a pin, right column shows the hint and `+` keeps the picker. Transport keys work in every state; zen unchanged. Panel state + pinned URI persist via `core/state`. Logic in new packages, panel state machine in its own small type.

## Acceptance criteria

- [ ] Goldens for closed / side / full (with and without pin) at 80×24 and 160×48.
- [ ] `t` + `+` sends one add-tracks request for the pinned playlist with no picker (assert after `fakedaemon.Reset()`).
- [ ] `t` on a non-editable playlist shows "Can't edit <name>", sends nothing.
- [ ] Restart via `newHarnessIn` restores panel state and pin.
- [ ] `t` ignored while typing; `t` and new `P` behaviour in key table and full help.
- [ ] Tests at the A0 harness / package seam named in the spec's Testing Decisions.
- [ ] `make build`, `go vet ./...`, `go test -race ./...` pass.
