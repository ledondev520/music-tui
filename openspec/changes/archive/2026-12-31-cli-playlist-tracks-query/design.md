# Design
- `runPlaylistTracks(st, name, query, stdout, stderr)` and `runPlaylistTracksJSON(st, name, query, stdout, stderr)` apply `filterTracksByQuery(tracks, query)` after `GetPlaylistTracks` (blank query keeps all).
- `cliArgs` adds `playlistTracksQuery string`? Reuse `exportQuery` field (`cliArgs.exportQuery`) passed from `*exportQuery` to both run functions in main.go; validation allows `playlistQuerySet` when `playlistTracksSet || playlistTracksJSONSet`.
- Help text and README describe `--query` pairing with the listing modes.
