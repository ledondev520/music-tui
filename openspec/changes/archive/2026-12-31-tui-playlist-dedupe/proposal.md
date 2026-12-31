# TUI playlist dedupe action

## Why
The CLI already has `--dedupe-playlist` / `--dedupe-all-playlists` (shared `DuplicateIdentity` + highest-quality-first rule), and the queue overlay now has `D` dedupe, but the playlist tracks view has no in-place dedupe action. Add one matching the CLI semantics and the existing playlist shuffle/sort undo pattern.

## What Changes
- New action `playlist.dedupe` bound to `D` in the playlist tracks scope (`scopePlaylistTracks`), listed in the help overlay and README generated key table.
- Triggering it removes duplicate songs (same lower-case artist/album/title identity as the CLI, keeping the highest-quality copy and first occurrence on ties), rewrites the playlist order, clears an active playlist search filter, moves the cursor to the first kept track, and shows a localized transient status (`Removed N duplicate tracks from <playlist>`); no duplicates or empty/lone-track playlist is a silent no-op.
- Undo via `playlist.undo` (`u`) within the 5-second window restores the previous track order and cursor (same `undoKindOrder` snapshot as shuffle/sort).
