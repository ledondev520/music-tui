# Design: playlist-prefix-prepend

- `cmd/music-tui/cli_playlist.go`:
  - `runPlaylistPrepend(st, name string, paths []string, dryRun bool, stdout, stderr io.Writer) int`
    resolves the playlist with `lookupPlaylistForCLI`, resolves paths with
    `resolveCLITrackIDs`, then calls a new
    `prependPlaylistTrackIDs(st, pl, ids, dryRun, stdout, stderr) int` which
    inserts each ID at position `pos` starting at 0 (incrementing as each is
    inserted so the final order matches argument order), skipping IDs already
    in the playlist, and prints `Prepended`/`Would prepend` summary.
  - `runPrependPlaylist(st, srcName, dstName, query, sortBy string, limit int, dryRun bool, stdout, stderr io.Writer) int`
    mirrors `runMergePlaylist` structure: resolve source, filter/sort/limit,
    handle Favorites destination like merge, create missing destination, or
    insert into existing destination at position 0 using
    `InsertTrackAtPosition` in reverse iteration or sequential increasing
    positions (use `insertPlaylistTrackIDs` with position 0 — it inserts each
    in order so the block stays in source order).
- `cmd/music-tui/cli_args.go`: fields `playlistPrepend string`,
  `prependPlaylist string`; flags + help lines; validation blocks mirroring
  `--playlist-add` and `--merge-playlist`; `modeCount` slots
  `(playlistAddSet || playlistInsertSet || playlistPrependSet)` and
  `(mergeSet || prependPlaylistSet)`; conflict switch cases; dry-run
  allow-list; return fields.
- `cmd/music-tui/main.go`: dispatch next to `--playlist-add` / `--merge-playlist`.
- README rows and `main_test.go` flags slice; tests in
  `cmd/music-tui/main_playlist_prepend_test.go`.
