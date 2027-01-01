## Why

The listening-statistics overlay (`8`) only offers play / enqueue / export / close. The other list overlays (queue, recent, top played, duplicates) also expose `a` (add to playlist), `L` (toggle favorite), `i` (track info) and `c` (jump to the playing track); users acting on a most-played track currently have to close the overlay and find it elsewhere.

## What Changes

- Bind `library.add_to_playlist` (`a`), `library.like` (`L`), `library.track_info` (`i`) and `nav.jump_playing` (`c`) in the listening-statistics overlay scope; they operate on the cursor's most-played track.
- `a` opens the shared add-to-playlist overlay for the selected top track (no-op when the track left the library).
- `L` toggles the favorite state through the shared like target; `i` opens track info for the selected top track; `c` moves the cursor to the top-track row of the currently playing track, or shows a transient status when the playing track is not in the top list.
- Like / info targets resolve the listening-statistics cursor track (also while the search input is open).
- README generated key table, help fixtures, i18n descriptions and tests updated.

## Capabilities

- `playback-history`: listening-statistics overlay cursor actions.
- `keybinding-system`: `library.add_to_playlist`, `library.like`, `library.track_info` and `nav.jump_playing` bindings in the listening-statistics overlay scope.

## Impact

- `internal/tui/keymap.go`, `keys.go`, `listening_stats.go`, `render_overlays.go` (info), tests, README, golden fixtures.

## Non-Goals

- No new destructive action; no change to play-log or stats data.
