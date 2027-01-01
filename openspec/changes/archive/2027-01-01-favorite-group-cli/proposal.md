# Proposal: favorite-group-cli

## Why

The CLI already favorites or unfavorites a list of tracks, search-query
matches or a whole playlist, and the TUI can toggle Favorites for a whole
duplicate group or listening-stats artist / album / genre group with `L`.
Users scripting the library cannot do the same group-level toggle from the
command line.

## What Changes

- Add `--favorite-group <字段>=<值>` (repeatable), where the field is `artist`,
  `album`, `genre` or `album_artist` (case-insensitive) and matching follows
  the TUI group matching rules (artist: track artist falling back to album
  artist, case-insensitive; album: album name case-insensitive; genre:
  case-insensitive; album_artist: exact case-insensitive).  Multiple selectors
  are unioned and deduplicated.
- Toggle semantics match the TUI `L` group toggle: if any selected track is
  already in Favorites, every favorited selected track is removed; otherwise
  every selected track is added.  Prints `Unfavorited N tracks` /
  `Favorited N tracks`, or the `Would ...` preview with `--dry-run`.
- Validation: blank field or value, unknown field, empty selector and mode
  conflicts exit 2; unknown values simply match zero tracks (existing
  `--favorite-search` behavior).
