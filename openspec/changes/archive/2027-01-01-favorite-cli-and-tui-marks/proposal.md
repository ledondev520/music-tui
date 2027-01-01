## Why

Favorites are a first-class playlist in the TUI (`L` toggles, hearts mark rows in the Library, queue, recent and top-played lists), but the CLI can only reach them indirectly through `--playlist-add favorites`. There is no one-shot CLI command to favorite/unfavorite tracks or to list favorites, and scripted users must know about the reserved playlist name. In addition, the duplicate report overlay (`7`) does not show favorite hearts on its rows or honour `L` yet (that landed in round 510); its rows should visually mark favorited best members like the other overlays.

## What Changes

- New CLI flags:
  - `--favorite <path>` (repeatable) adds track paths to the built-in favorites playlist and exits, printing `Favorited N tracks`.
  - `--unfavorite <path>` (repeatable) removes them, printing `Unfavorited N tracks`.
  - `--list-favorites` / `--list-favorites-json` list the favorites playlist tracks (same text/JSON shape as `--playlist-tracks`, honours `--query` / `--sort-by` / `--limit`).
  - `--clear-favorites` clears the favorites playlist (`--dry-run` prints `Would clear N favorites`).
- All new modes are mutually exclusive with other modes, counted in `modeCount`, listed in `--help` (`Playlists:` group), listed in `TestHelpIsGroupedAndComplete`, documented in README's command table, and covered by tests.
- Duplicate report rows (`7`) gain the same leading favorite-heart column as the recently-played / most-played overlays when the favorites set is loaded (best member's favorite state), so `L` gives visible feedback.
- Spec deltas for `cli-launcher` and `playlist-management`; CHANGELOG updated.

## Capabilities

- `cli-launcher`: favorite CLI modes.
- `playlist-management`: favorites membership semantics shared by CLI and TUI.

## Impact

- `cmd/music-tui/cli_args.go`, `cli_playlist.go` (or a new `cli_favorites.go`), `main.go`, tests; `internal/tui/render_overlays.go` (duplicate rows), tests; README.

## Non-Goals

- No new playlist storage; favorites stays the built-in `favorites` playlist.
- No change to `--playlist-add favorites` behaviour.
