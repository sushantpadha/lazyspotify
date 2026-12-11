# 07 Queue `a` + `Q` overlay

Status: ready-for-agent
Branch: t/c07-queue
Blocked by: 01, 02

## What
Spec "C1 Queue".
- `a` (panel open) on a track row → `add_to_queue`. Album/playlist row → resolve its tracks the way
  the app already does for album/playlist track lists, enqueue in order, cap 100, one notice.
  Artist row → notice.
- `Q` opens the overlay (ticket 02) from `GET /player/queue?limit=20`: section "Next up" for
  provider `queue`, "Next from <context name>" for `context` (context name from what the app
  already knows about the playing context; fallback "Next from context").
- `enter` → `/player/skip_to {index, uri}`; `x` on a queue row → `/player/queue/remove`; both
  refresh the list. Refresh on `metadata` events while open. `esc`/`Q` close.
- Logic outside hot files.

## Done when
- Harness test: enqueue 2 tracks then `Q` shows them in order (fake daemon queue state) — golden.
- Tests: album `a` enqueues N requests in order with cap; `enter` and `x` request bodies; `x` on a
  context row sends nothing.
- `make build`, `go vet ./...`, `go test -race ./...` pass.
