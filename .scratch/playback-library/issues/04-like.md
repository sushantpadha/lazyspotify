# 04 Like `L` + ♥

Status: ready-for-agent
Branch: t/c04-like
Blocked by: 02

## What
Spec "C3 Like". New package `core/library` (liked cache per URI for the session, toggle with
optimistic update + rollback). On each `metadata` event, fetch liked state of the playing track
unless cached. `L` toggles on the target track (ticket 02 helper). ♥ beside the playing title in
the player display when liked. Notices per spec.

## Done when
- Harness tests: toggle sends the right request and shows ♥ (golden); 500 response rolls back ♥
  and shows the error notice; `L` on an album row shows `Select a track to like`; liked fetch on
  metadata is cached (second metadata for the same URI makes no request).
- `make build`, `go vet ./...`, `go test -race ./...` pass.
