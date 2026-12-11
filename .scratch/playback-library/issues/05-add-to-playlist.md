# 05 Add to playlist `+`

Status: ready-for-agent
Branch: t/c05-add-to-playlist
Blocked by: 02

## What
Spec "C4". `+` on the target track opens the overlay (ticket 02) with the user's editable
playlists from `/library/playlists` (owned by the user or collaborative; the user id is known
from the Spotify client at startup) and `✓` from `/library/playlists/contains`. Filter input on.
`enter` adds via `/library/playlists/add_tracks`; `✓` rows ask y/n first. Notices per spec.

## Done when
- Harness tests: filter narrows rows; ✓ marks shown (golden); add request body correct; duplicate
  confirm y adds, n cancels; non-track target shows the notice.
- `make build`, `go vet ./...`, `go test -race ./...` pass.
