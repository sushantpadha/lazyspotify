# 03 Filter current list `f`

Status: ready-for-agent
Branch: t/d03-filter
Blocked by: 01

## What
Spec "D3". Filter logic in a small package (e.g. `ui/v1/medialist/filter.go` or `core/textutil`
match func) — no new dependency. Wiring in medialist/mediapanel, keeping hot files thin.
Fetch-all-pages before filtering when total ≤ 500 and more pages exist.

## Done when
- Unit tests for matching/ranking.
- Harness: type `f` + text narrows rows (golden); `esc` restores full list and cursor; multi-page
  list ≤ 500 triggers fetch of remaining pages before filtering (fake Web API request log).
- `/` search still works unchanged.
- `make build`, `go vet ./...`, `go test -race ./...` pass.
