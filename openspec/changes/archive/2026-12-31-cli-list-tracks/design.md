# Design
- `runListTracks(st, outPath, absolute, stdout, stderr)` reuses `matchLibraryTracks(st, "")`? No — blank query matches all via `TokenizeSearch("") == []` and `TrackMatchesTokens` true for empty tokens; simpler and explicit: `st.AllTracks()` directly. With outPath uses `writeM3U(trackExporter{label:"library", absolute}, ...)`.
- `runListTracksJSON(st, stdout, stderr)` builds []playlistTrackJSON via `playlistTrackJSONFrom(&tracks[i])`.
- `--export-out` validation allows it with `--list-tracks`; `--absolute` m3uMode includes `listTracksSet && exportOut != ""`.
