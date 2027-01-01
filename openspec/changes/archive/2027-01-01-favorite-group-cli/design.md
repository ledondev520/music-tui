# Design: favorite-group-cli

- `cmd/music-tui/cli_favorites.go`: add `favoriteGroupSelector{field, value}`
  parse helper `parseFavoriteGroupSelectors(raw []string) ([]favoriteGroupSelector, error)`,
  `tracksForFavoriteGroupSelectors(st, sels)` reading `st.AllTracks()` and
  filtering with case-insensitive field comparisons mirroring the TUI's
  `listeningStatsArtistMatch` / `listeningStatsAlbumMatch` / genre match;
  `runFavoriteGroup(st, selectors []string, dryRun bool, stdout, stderr io.Writer) int`
  resolves IDs, checks `IsTrackInPlaylist` for any favorited member, then
  calls existing `applyFavoriteMembership(st, ids, add, dryRun, ...)`.
- `cli_args.go`: field `favoriteGroup []string` + flag `favorite-group`
  (repeatable `stringListFlag`), help line, validation block, `modeCount` slot
  merged into the favorite group `(favoriteSet || favoriteSearchSet ||
  favoritePlaylistSet || favoriteGroupSet)`, conflict cases, dry-run allow
  list, return field.
- `main.go`: dispatch after `cli.favoritePlaylist`.
- README row and `main_test.go` flags slice.
- Tests: `cmd/music-tui/main_favorite_group_test.go`.
