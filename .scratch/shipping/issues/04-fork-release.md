# E04: Fork release pipeline and daemon pin

Status: ready-for-agent
Branch: t/e04-fork-release
Blocked by: settings/03, playlists/02, shipping/01, shipping/02, shipping/03

## What to build

Spec E3, stories 30–35. Tag the daemon fork at the commit the app needs (e.g. `v0.8.0-lazyspotify.1`) and push the tag to remote `fork`. Point `packaging/release-manifest.yaml` at `sushantpadha/go-librespot` + that tag + commit. Version `<upstream>+fork.N` in the manifest and `debian/changelog`; `Recommends: cava`. Add a smoke-test job (install the `.deb` in `ubuntu:26.04`, run `--version` and `doctor --no-network`). Gate AUR/Homebrew/RPM/site jobs on the upstream repo name. Push tags only to the user's fork.

## Acceptance criteria

- [ ] Manifest validator passes with the fork pin.
- [ ] Release workflow run on a test tag on the fork produces the `.deb` and passes the smoke job.
- [ ] Upstream-only jobs skipped on the fork.
- [ ] Packaged binary's queue works (`/player/queue` lists > 32 when queued).
- [ ] Tests at the A0 harness / package seam named in the spec's Testing Decisions.
- [ ] `make build`, `go vet ./...`, `go test -race ./...` pass.
