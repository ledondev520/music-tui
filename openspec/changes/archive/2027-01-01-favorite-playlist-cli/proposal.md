# Proposal: favorite-playlist-cli

## Why

Favorites can be mutated by track path (`--favorite` / `--unfavorite`) or by
search query (`--favorite-search` / `--unfavorite-search`), and `--list-favorites`
lists them, but there is no way to favorite or unfavorite every track of an
existing playlist in one command (e.g. promoting a "Mix" playlist into
Favorites, or clearing a whole playlist's favorites).

## What Changes

- Add one-shot `--favorite-playlist <name>` and `--unfavorite-playlist <name>`:
  load the named playlist's tracks (library order) and add / remove each from
  the built-in Favorites playlist, counting only membership changes and
  printing `Favorited N tracks` / `Unfavorited N tracks`; `--dry-run` prints
  `Would favorite N tracks` / `Would unfavorite N tracks`; unknown playlist
  exits 1; blank names, combining both or combining with the other favorite
  mutation flags exit 2; conflicts with other one-shot modes exit 2.
- Help output, README command-line table and CHANGELOG updated; tests in
  `cmd/music-tui/main_favorite_playlist_test.go`.
