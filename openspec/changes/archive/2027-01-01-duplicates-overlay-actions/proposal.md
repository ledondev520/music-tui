## Why

The duplicate report overlay (`7`) only exposes play / enqueue / search / close. The recently added listening-statistics overlay and the other list overlays also offer `a` (add to playlist), `i` (track info), `L` (toggle favorite) and `c` (jump to the playing track). In the duplicate report those actions are most useful on the best member of the selected group — the same track `Enter` plays.

## What Changes

- Bind `library.add_to_playlist` (`a`), `library.track_info` (`i`), `library.like` (`L`) and `nav.jump_playing` (`c`) in the duplicate report overlay scope, all acting on the selected group's best member.
- `a` opens the shared add-to-playlist overlay for the best member; `i` opens track info for it; `L` toggles its favorite state; `c` moves the cursor to the first duplicate group that contains the currently playing track, or shows a transient status when it is not in any duplicate group.
- Extend the search-scope handler so `a` / `i` / `L` / `c` work while the `/` filter input is open (via the shared search action routing where applicable) and the like/info targets resolve the duplicate-report cursor track.
- README generated key table, i18n descriptions and tests updated.

## Capabilities

- `playback-history`: duplicate report overlay cursor actions.
- `keybinding-system`: `library.add_to_playlist`, `library.track_info`, `library.like` and `nav.jump_playing` bindings in the duplicate report overlay scope.

## Impact

- `internal/tui/keymap.go`, `keys.go`, `duplicates.go`, tests, README.

## Non-Goals

- The overlay stays read-only with respect to the library; no destructive action.
- No change to duplicate grouping.
