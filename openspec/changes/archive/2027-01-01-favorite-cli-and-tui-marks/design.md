## Context

`store.FavoritesPlaylistID = "favorites"` is created lazily by the store when first written. `lookupPlaylistForCLI` already maps the literal name `favorites` (case-insensitive) to the built-in playlist. `runPlaylistTracks` / `runPlaylistTracksJSON` render playlist tracks. `cmdToggleFavorite` in the TUI calls `st.IsTrackInPlaylist(FavoritesPlaylistID, id)` / `st.AddTrackToPlaylist` / `st.RemoveTrackFromPlaylist`.

## Decisions

- New file `cmd/music-tui/cli_favorites.go`:
  - `favoriteTrackIDs(st, paths) ([]string, ok)` resolves paths to library IDs (shared `resolveCLITrackIDs`), dedupes preserving order.
  - `runFavoriteTracks(st, paths []string, add, dryRun bool, stdout, stderr io.Writer) int`: for add, counts tracks not yet in favorites, prints `Would favorite N tracks` on dry-run else adds at end and prints `Favorited N tracks`; for remove, counts current members, prints `Would unfavorite N tracks` / `Unfavorited N tracks`. Unknown paths fail via `resolveCLITrackIDs` like `--playlist-add`.
  - `runClearFavorites(st, dryRun bool, stdout, stderr io.Writer) int`: counts favorites members; prints `Would clear N favorites` or `Cleared N favorites` (clears playlist tracks only, playlist remains).
  - `--list-favorites` / `--list-favorites-json` delegate to `runPlaylistTracks(st, store.FavoritesPlaylistID, query, sortBy, limit, ...)` and `runPlaylistTracksJSON`.
- `cli_args.go`: flags `favorite`, `unfavorite` (`stringListFlag`, repeatable, non-empty validation), `listFavorites`, `listFavoritesJSON`, `clearFavorites`; add to `--query`/`--sort-by`/`--limit` allow lists for the list modes; add to `--dry-run` allow condition; `modeCount` slice; conflict cases; cliArgs fields `favoritePaths`, `unfavoritePaths`, `listFavorites`, `listFavoritesJSON`, `clearFavorites`; help lines under `Playlists:`; `main_test.go` flags slice.
- Duplicate overlay: in `renderDuplicatesOverlay`, when `a.favoriteSetReady` is true and the group's best member is favorited, prefix the row with `a.favoriteMark(id)` (same glyphs as other overlays); row width math includes the 2-column heart like the top-played overlay.
- README command table rows for the new flags; `go generate ./...` for the key table (unchanged) and confirm single `# music-tui`.

## Risks

- `--list-favorites` reuses the playlist-tracks command which errors if the favorites playlist row does not exist yet; test the fresh-store path and make it print an empty list instead when the favorites playlist is absent (resolve via `store.FavoritesPlaylistID` directly without `lookupPlaylistForCLI`).
