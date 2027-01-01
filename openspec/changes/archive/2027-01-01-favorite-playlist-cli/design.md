# Design: favorite-playlist-cli

- `cliArgs.favoritePlaylist string`, `unfavoritePlaylist string`; flags
  `--favorite-playlist <name>` / `--unfavorite-playlist <name>`.
- `cli_favorites.go`: extract `applyFavoriteMembership(st, ids []string, add,
  dryRun bool, stdout, stderr io.Writer) int` from the shared loop currently
  duplicated in `runFavoriteTracks` and `runFavoriteSearchMutation`; add
  `runFavoritePlaylist(st, name string, add, dryRun bool, stdout, stderr
  io.Writer) int` using `lookupPlaylistForCLI` and `st.GetPlaylistTracks`,
  then the shared helper.
- `cli_args.go`: validate non-empty names; conflict with each other and with
  `favoriteSet/unfavoriteSet/favoriteSearchSet/unfavoriteSearchSet` (exit 2);
  `--dry-run` allow list; `modeCount` slots
  `(favoriteSet || favoriteSearchSet || favoritePlaylistSet)` and
  `(unfavoriteSet || unfavoriteSearchSet || unfavoritePlaylistSet)`; conflict
  switch cases; help lines; cliArgs return.
- `main.go` dispatch beside the favorite-search branches.
