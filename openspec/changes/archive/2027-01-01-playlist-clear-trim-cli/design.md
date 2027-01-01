# Design: playlist-clear-trim-cli

- `cliArgs`: `clearPlaylist string`, `trimPlaylist string`.
- `cli_playlist.go`:
  - `runClearPlaylist(st, name, dryRun, stdout, stderr)`: lookup via
    `lookupPlaylistForCLI`, `st.ClearPlaylistTracks(pl.ID)` (store returns
    removed count), dry-run counts via `st.PlaylistTrackCount`.
  - `runTrimPlaylist(st, name string, position int, dryRun, stdout, stderr)`:
    lookup, count before/after or `st.TrimPlaylistFrom(pl.ID, position)`
    which returns removed count; clamp negative position to 0 before calling.
- `cli_args.go`: flags `--clear-playlist <name>`, `--trim-playlist <name>`;
  `trimPlaylistSet` requires `--to-position`; `--to-position` allowance
  extended with `trimPlaylistSet`; both added to `--dry-run` allow list,
  `modeCount`, conflict switch, and cliArgs return.
- `main.go` dispatch before `playlistRemove`.
- Tests `cmd/music-tui/main_playlist_clear_trim_test.go`; README row and
  CHANGELOG bullet.
