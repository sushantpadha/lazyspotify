# G01: Daemon playlist create / rename / move / remove endpoints

Status: ready-for-agent
Branch: t/g01-daemon-endpoints (in ../go-librespot, off lazyspotify-queue)
Blocked by: None (can start immediately)

## What to build

Spec `.scratch/playlists/spec.md`, Implementation Decisions "Daemon first". **First** verify against the live daemon (port 4040) that the internal playlist service accepts creating a playlist from a librespot session; if not, stop and report (the Web API fallback needs a user decision). Then add to `api-spec.yml`, regenerate, implement with the existing playlist4 change machinery: `POST /library/playlists/create {name} → {uri}` (private, top of rootlist), `/rename {playlist_uri, name}`, `/move_track {playlist_uri, uri, from, to}` (409 on mismatch), `/remove {playlist_uri}` (rootlist remove = delete for owner, unfollow otherwise). Merge into `lazyspotify-queue`, push to remote `fork` only.

## Acceptance criteria

- [ ] Live check of create done and noted in the ticket's Comments.
- [ ] `test_unit` tests per endpoint: right delta, one retry on revision conflict, 409 on uri/position mismatch, create inserts at rootlist top.
- [ ] `go test -tags "test_unit test_integration" ./...` passes in the daemon; `make daemon` in the app builds it.
- [ ] Pushed to `fork` (never `origin`).
- [ ] Tests at the A0 harness / package seam named in the spec's Testing Decisions.
- [ ] `make build`, `go vet ./...`, `go test -race ./...` pass.

## Comments

- Live check pending, daemon not running (nothing on 127.0.0.1:4040). The endpoints are built and unit-tested against a fake playlist service, but whether Spotify's playlist service accepts `POST /playlist/v2/playlist` (body `playlist4.ListUpdateRequest` with the name attribute, reply `CreateListReply{uri}`) from a librespot session is unverified. The request shape is from the protos plus what the web client is known to do; the rootlist add is `ADD` with `add_first` on `/playlist/v2/user/<user>/rootlist/changes`, remove is `REM` with `items_as_key`. Two details to check on the first real run: that create returns 200 (not 403), and that `Mov.to_index` is the post-removal index (the daemon assumes it is). Commit on `t/g01-daemon-endpoints`; not merged or pushed.
