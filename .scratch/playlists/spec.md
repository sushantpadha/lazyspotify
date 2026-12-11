# Playlist editing (lane G)

Status: ready-for-agent

Grilled 2026-12-11 (session 5, Q22–Q23, Q25–Q31). Blocked by lane F (full-screen view and pinned
target). Daemon work first, in `../go-librespot` branch `lazyspotify-queue` (fork
`sushantpadha/go-librespot`).

## Problem Statement

The user can add songs to playlists and see whether a song is already in one, but cannot create
a playlist, rename one, take a song out, change the order or get rid of a playlist without
opening another Spotify client. Building a playlist from the terminal stops halfway.

## Solution

Five playlist actions, each on its own key, available wherever a playlist's songs or the
playlist list are shown (side panel, full-screen columns): `c` create (private), `e` rename,
`x` remove song, `J`/`K` move song down/up, `D` delete own playlist or unfollow someone else's
(y/n confirm). All go through new or existing daemon endpoints that use Spotify's internal
playlist service, not the rate-limited Web API. Playlists the user can't edit answer
"Can't edit <name>".

## User Stories

1. As a user, I want `c` to create a new playlist after asking for a name, so that I can start one without leaving the app.
2. As a user, I want new playlists private, so that nothing I'm drafting is public.
3. As a user, I want the new playlist to appear at the top of my playlist list straight away, so that I can open it.
4. As a user in full screen, I want a playlist I just created to be pinned as the target automatically, so that I can start adding songs immediately.
5. As a user, I want `esc` in the name prompt to cancel, so that a stray `c` does nothing.
6. As a user, I want an empty name refused with a message, so that I don't create unnamed playlists.
7. As a user, I want `e` on a playlist (in the playlist list, or on the pinned target) to rename it with the current name pre-filled, so that I can fix typos.
8. As a user, I want `x` on a song in a playlist's song list to remove that song immediately, so that pruning is fast.
9. As a user, I want `x` to remove exactly the row I selected when the same song appears twice, so that duplicates are handled correctly.
10. As a user, I want `J` / `K` to move the selected song down / up one place and keep it selected, so that I can reorder by holding the key.
11. As a user, I want moves applied to Spotify as I make them, so that other devices see the new order.
12. As a user, I want `D` on my own playlist to ask "Delete <name>? y/n" and delete it on `y`, so that removal is deliberate.
13. As a user, I want `D` on someone else's playlist to ask "Unfollow <name>? y/n", so that I can tidy my library.
14. As a user, I want a deleted or unfollowed playlist to disappear from the list and to be unpinned if it was the target, so that the UI never points at a gone playlist.
15. As a user, I want `x`, `J`, `K` and `e` on a playlist I can't edit to show "Can't edit <name>", so that I know why nothing happened.
16. As a user, I want collaborative playlists to count as editable, so that shared playlists work.
17. As a user, I want the keys to work in the side panel as well as full screen, so that full screen is comfortable, not required.
18. As a user, I want the keys ignored while I'm typing in search, filter or a name prompt, so that typing never edits playlists.
19. As a user, I want a failed action (offline, playlist changed elsewhere) to show an error and leave the list as Spotify has it, so that what I see is true.
20. As a user, I want the list to refetch after every successful edit, so that the view matches Spotify.
21. As a user, I want Liked Songs, albums and artists to answer `x`/`J`/`K`/`e`/`D` with nothing (no error spam), so that the keys only mean something on playlists. (`L` is how Liked Songs are edited.)
22. As a user, I want full help (`?`) to list the five keys, so that I can find them.

## Implementation Decisions

- **Daemon first.** New daemon endpoints, documented in the daemon's `api-spec.yml`, regenerated API code, implemented with the existing playlist4 change machinery (the code behind `add_tracks` / `remove_track`: fetch revision, send a list-changes delta, retry once on a revision conflict).
  - `POST /library/playlists/create` `{name}` → `{uri}`. Creates the playlist through the playlist service and adds it to the top of the user's rootlist. Private (not published).
  - `POST /library/playlists/rename` `{playlist_uri, name}`. List-attributes update of the name.
  - `POST /library/playlists/move_track` `{playlist_uri, uri, from, to}`. A single-item move delta. `uri` must match the item at `from`, otherwise 409, like `remove_track`'s position check.
  - `POST /library/playlists/remove` `{playlist_uri}`. Removes the playlist from the user's rootlist. For the owner this is Spotify's "delete"; for others it is unfollow. One endpoint covers both, as Spotify models them the same way.
  - Existing `POST /library/playlists/remove_track` (with `position`) is reused for `x`.
  - None of these retry on 5xx in the app client (CLAUDE.md rule for non-idempotent POSTs).
- **App client** gains one method per endpoint in the lane C daemon client and the matching fake-daemon handlers.
- **New package for playlist actions** (UI-free): decides whether an action applies to the selected item (playlist vs song-in-playlist vs other), checks `can_edit` from the daemon's library playlist listing, and turns results into app messages. The hot files only route the five keys.
- **Name prompt** is a small text input overlay used by create and rename. It must be reported by `textInputFocused()` / `mediaCenter.TypingActive()`.
- **Confirm prompt** for `D` reuses the y/n confirm from F's "Reset all".
- **Row identity for `x` / `J` / `K`.** Rows of a playlist's song list carry their position in the playlist (the daemon's `/context/tracks` order). Requests send `uri` + position; the daemon rejects with 409 if they no longer match, and the app refetches and shows "Playlist changed, refreshed".
- **Move feel.** The app moves the row locally as soon as the key is pressed and sends the request; on failure it refetches. Key repeat may queue several moves; they are sent one after another, never in parallel.
- **Playlist list source.** After create / rename / remove, the playlist list is refetched. If E1's cache is in place, these actions also invalidate the cached playlist-list pages.
- **Keys:** `c`, `e`, `x`, `J`, `K`, `D`, added to the key table in `CLAUDE.md` under G. Check none clash with existing bindings in the panel context (they are free today).

## Testing Decisions

- **Daemon seam:** daemon unit tests (`test_unit` tag) per endpoint, driving the API request through the same path as the existing library write tests with a fake playlist service: correct delta sent, revision conflict retried once, position/uri mismatch → 409, rootlist insert at top for create, rootlist remove for remove.
- **App seam:** the A0 harness with the fake daemon: each key on an editable playlist sends the expected request sequence (assert after `fakedaemon.Reset()`); "Can't edit" on a non-editable one sends nothing; keys ignored while typing; `D` sends nothing on `n`; create pins in full screen; 409 → refetch + message; view goldens for the name prompt and confirm prompt.
- Prior art: daemon `library_write_test.go` and `library_test.go`; app lane C playlist add tests and the picker goldens.

## Out of Scope

- Public/private toggle, description or cover image editing.
- Folder management (rootlist folders).
- Multi-select, drag-style bulk moves, sorting by column.
- Undo for `x`.
- Editing Liked Songs order.

## Further Notes

- After G lands, the release pin bump in E3 must point at a daemon commit that includes these endpoints.
- Verify against the live daemon that the playlist service accepts the create call from a librespot session before building the app side. If it doesn't, stop and report; the Web API fallback would cost quota and needs a user decision.
