# Design: playlist-merge-search

- `runMergePlaylist(st, srcName, dstName, query, sortBy string, limit int,
  dryRun bool, stdout, stderr io.Writer)`: after `GetPlaylistTracks(src.ID)`,
  apply `filterTracksByQuery`, `sortTracksByField`, `applyLimit` (same helpers
  used by `--playlist-add-search`).  The downstream branches (Favorites
  destination, missing destination creation, existing destination append and
  dry-run previews) stay structurally identical, only operating on the
  filtered `srcTracks` list.
- `cli_args.go`: add `mergeSet || playlistDiffSet`?  No — only `mergeSet` must
  now be accepted by `--query`, `--sort-by`, `--limit`; `--dry-run` already
  allows `mergeSet`.  Add `mergeSet` to the validation conditions and update
  the error messages; `cli.dryRun` and `cli.exportQuery`, `cli.sortBy`,
  `cli.historyLimit` are already returned.
- `main.go`: pass `cli.exportQuery, cli.sortBy, cli.historyLimit` to
  `runMergePlaylist`.
