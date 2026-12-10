# 04 core/state

Status: ready-for-agent
Branch: t/a04-core-state

## What

Package `core/state`: the single place on-disk app state is read and written.

- `Dir() (string, error)`: `$LAZYSPOTIFY_STATE_DIR` if set, else `$XDG_STATE_HOME/lazyspotify`,
  else `~/.local/state/lazyspotify`; on macOS `~/Library/Application Support/lazyspotify/state`.
  Created `0700` on first save.
- `Load[T any](name string) (T, error)`: missing file returns the zero value and no error.
  Corrupt file (bad JSON or unknown version) is renamed to `<name>.corrupt-<unix ts>` and the
  zero value is returned with no error (log a warning).
- `Save[T any](name string, v T) error`: JSON in an envelope `{"version":1,"data":...}`,
  written to a temp file in the same dir, fsync, rename, `0600`. Concurrent `Save`s to the same
  name never leave a torn file (serialize per name with a mutex; rename is atomic).
- `name` must be a plain file name; nested names like `cache/x` are allowed for E1, reject `..`.

Mirror the behaviour of `core/auth/file_store.go` (quarantine, temp-file sweep, dir sync).
Reuse its helpers if they can be lifted without churn; otherwise copy the small pieces.

## Done when

- Tests: round trip; missing file; corrupt file is quarantined and zero value returned;
  50 goroutines saving different values to one name, then the file always decodes to one of them;
  `..` rejected; file mode `0600`.
- `make build` and `go test ./...` pass.
