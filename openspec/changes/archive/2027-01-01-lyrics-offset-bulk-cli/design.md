# Design: lyrics-offset-bulk-cli

- Extract `applyLyricsOffset(st, ids []string, offsetMs int64, dryRun bool, stdout, stderr io.Writer) int`
  in `cmd/music-tui/cli_lyrics.go` that clamps, writes each
  `lyrics_offset.<id>` setting and prints the existing
  `Would set lyrics offset for N tracks to %+.1fs` / `Set ...` summary.
  `runLyricsOffsetSearch` resolves matches through `matchLibraryTracks` then
  delegates; new `runLyricsOffsetPlaylist` resolves the playlist with
  `lookupPlaylistForCLI`, loads its tracks and delegates.
- Add `runRemoveLyricsOffsets(st, playlists, queries []string, dryRun bool, stdout, stderr io.Writer) int`
  in `cmd/music-tui/cli_lyrics.go`: resolve query matches via
  `matchLibraryTracks`, resolve playlists via `lookupPlaylistForCLI` +
  `GetPlaylistTracks`, union the IDs, keep only IDs with an existing
  `lyrics_offset.<id>` setting (read with `SettingsWithPrefix`), delete with
  `DeleteSettings`, print `Removed N lyrics offsets` /
  `Would remove N lyrics offsets`.
- `cli_args.go`: fields `lyricsOffsetPlaylist string`,
  `lyricsOffsetsRemoveSearch []string`, `lyricsOffsetsRemovePlaylist []string`;
  flags, help lines, `--offset-ms` allow-list, conflict checks, `modeCount`
  slots and the conflict switch; return fields.
- `main.go`: dispatch after `cli.lyricsOffsetSearch` and near
  `cli.clearLyricsOffsets`.
- README: add rows in the 设置与数据 table; regenerate nothing else.
- Tests: `cmd/music-tui/main_lyrics_offset_bulk_test.go`.
