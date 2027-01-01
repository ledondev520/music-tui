# Proposal: playlist-clear-trim-cli

## Why

The TUI can clear a playlist (`C`) and remove every track after the cursor
(`X`) with undo, and the store exposes `ClearPlaylistTracks`/`TrimPlaylistFrom`,
but the CLI has no way to empty a user playlist or truncate its tail.  Scripts
and batch workflows need the same operations as one-shot flags.

## What Changes

- Add `--clear-playlist <name>`: removes every track from the named playlist
  (`--dry-run` prints `Would clear N tracks from <name>`, real run prints
  `Cleared N tracks from <name>`); unknown playlist exits 1; empty name,
  favorites-only handling stays via `--clear-favorites`, but clearing the
  built-in favorites playlist by name is allowed; conflicts exit 2.
- Add `--trim-playlist <name> --to-position <n>`: removes the track at
  zero-based position `n` and every track after it (clamped: `n <= 0` clears
  the playlist, `n >= len` removes nothing); prints `Removed N tracks from
  <name>`, `--dry-run` prints `Would remove N tracks from <name>`; negative
  positions exit 2; unknown playlist exits 1.
- Update `--help`, `--dry-run`/`--to-position` validation, `modeCount`,
  conflict messages, README command-line table and CHANGELOG.
