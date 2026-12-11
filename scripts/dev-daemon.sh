#!/usr/bin/env bash
# Build the patched go-librespot daemon for local development.
#
# Clones dubeyKartikay/go-librespot next to this repo (../go-librespot) if it is
# not there yet, checks out the commit pinned in packaging/release-manifest.yaml
# on first clone, and builds target/lazyspotify-librespot. `make run` and
# `make build` compile that path into the app, so no config edit is needed.
#
# Override the checkout location with DAEMON_SRC=/path/to/go-librespot.
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "${repo_root}/scripts/release/common.sh"

src="${DAEMON_SRC:-${repo_root}/../go-librespot}"
out="${repo_root}/target/lazyspotify-librespot"

missing=()
for pkg in libasound2-dev libogg-dev libvorbis-dev libflac-dev libmpg123-dev pkg-config; do
  dpkg -s "${pkg}" >/dev/null 2>&1 || missing+=("${pkg}")
done
if ((${#missing[@]})); then
  echo "Missing build dependencies. Install them with:" >&2
  echo "  sudo apt install ${missing[*]}" >&2
  exit 1
fi

if [[ ! -d "${src}/.git" ]]; then
  git clone "$(daemon_repo)" "${src}"
  git -C "${src}" checkout --quiet "$(daemon_commit)"
fi

"${repo_root}/scripts/release/build-librespot-daemon.sh" --source-dir "${src}" --output "${out}"
echo "Built ${out}"
