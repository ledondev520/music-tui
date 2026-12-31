# Design
- Store: add `MoveTrackToPosition(playlistID, trackID string, to int) error` built on `orderedValidTrackIDs` and `ReorderPlaylist`: unknown playlist/track returns nil (no-op), target clamped into `[0, n-1]`.
- CLI: `runMovePlaylistTrack(st, name, paths, to, dryRun, stdout, stderr)`; requires exactly one `--track`; resolves playlist with `lookupPlaylistForCLI`, path with `resolveCLITrackIDs`; confirms membership via `st.GetPlaylistTracks`. Flag validation: `--move-playlist-track` needs a playlist name, exactly one `--track`, and `--to-position`; non-negative.
