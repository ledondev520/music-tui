# Design: cli-playlist-order

- `cmd/music-tui/cli_playlist.go`:
  - `nonFavoritesPlaylists(pls []store.Playlist) []store.Playlist` returns a
    copy excluding the built-in Favorites playlist.
  - `runSortPlaylists(st, field string, dryRun bool, stdout, stderr io.Writer) int`
    loads `st.GetPlaylists()`, keeps non-Favorites, calls `sortPlaylistList(nonFav, field)`
    (already applies `--sort-desc` via `reverseIfSortDesc`), persists IDs via
    `st.ReorderPlaylists(ids)` unless dry-run, prints summary.
  - `runReversePlaylists(st, dryRun bool, stdout, stderr io.Writer) int`
    reverses non-Favorites order and persists via `ReorderPlaylists`.
- `cmd/music-tui/cli_args.go`: flags `sortPlaylists`, `reversePlaylists`;
  field `sortPlaylists`, `reversePlaylists` bools; validate `--sort-playlists`
  requires `--sort-by` with `validPlaylistSortBy`; `--sort-by` allow list
  includes `sortPlaylistsSet` (and switch case picks `validPlaylistSortBy`);
  `modeCount` and conflict switch entries; `--dry-run` allow list; help lines.
- `cmd/music-tui/main.go`: dispatch near `runSortPlaylist` / `runReversePlaylist`.
- README command table rows; `main_test.go` flags slice.
- Tests: `cmd/music-tui/main_playlist_order_test.go`.
