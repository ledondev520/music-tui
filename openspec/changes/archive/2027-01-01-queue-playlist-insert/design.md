# Design: queue-playlist-insert

- `cliArgs.queuePlaylistInsert string`; flag `--queue-playlist-insert <name>`
  with usage "insert the named playlist's tracks at --to-index and exit".
- `cli_queue.go`: extract `preparePlaylistForQueue(st, name, query, sortBy
  string, limit int, stderr) (store.Playlist, []library.Track, bool)` used by
  `runQueueFromPlaylist` and the new `runQueuePlaylistInsert`.  The latter
  converts track IDs and reuses `insertQueueIDs` from round 584 so status
  text, skip-existing and clamping match `--queue-insert`.
- `cli_args.go`: `--queue-playlist-insert` requires a non-empty name and
  `--to-index`; conflicts with `--queue-move`, `--queue-insert`,
  `--queue-insert-search`, `--queue-playlist` and `--queue-playlist-next`
  exit 2; add the flag to `--to-index`, `--query`, `--sort-by`, `--limit`,
  `--dry-run` allow lists, `modeCount` and the conflict switch; help line
  lists the flag.
- `main.go` dispatch before the other queue modes; `main_test.go` flags slice;
  README command-line table row and `--query` row; CHANGELOG bullet.
