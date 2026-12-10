# 03 App harness + golden snapshots

Status: ready-for-agent
Branch: t/a03-app-harness
Blocked by: 01, 02

## What

`ui/v1/app/harness_test.go` (package `app`, test-only):

- `newHarness(t, w, h) *harness`: starts `fakedaemon` and `fakewebapi`, builds a `Model`
  with the daemon-less player and the fake client wired in directly (no auth, no daemon
  process, no real config dir: point config/state/log dirs at `t.TempDir()` via env), sizes it,
  and drives it through startup so the player is ready.
- `h.Send(msg tea.Msg)`: runs `Update` and executes resulting `tea.Cmd`s synchronously
  (flatten `tea.Batch`/`tea.Sequence`; skip the global ticker and blocking event-wait cmds,
  or run them with a timeout) so tests are deterministic.
- `h.Key("x")`, `h.Emit(models.PlayerEvent)` (emits on the fake daemon and feeds the event
  into the model), `h.View() string` (ANSI stripped).
- `assertGolden(t, name, got)` with a package-level `-update` flag writing
  `testdata/<name>.golden`.

If the model needs a seam that test code in package `app` cannot reach, add the smallest
possible one and keep `model.go`/`update.go` changes to a few lines.

## Done when

- Test: boot at 120x40, emit a `metadata` event for "Test Song" by "Test Artist", assert the
  title appears in the view.
- Golden snapshots of the main screen at 80x24 and 120x40 after that event, committed.
- Running the suite twice gives identical output (no time-dependent text in goldens).
- `make build` and `go test ./...` pass.
