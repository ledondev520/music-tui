# Design
- `runListTracks(st, outPath, absolute, sortBy, stdout, stderr)` and `runListTracksJSON(st, sortBy, stdout, stderr)` load `st.AllTracks()`, apply `library.SortTracks(tracks, library.ParseSortOrder(sortBy))` when `sortBy != ""` (same helper used by `--sort-playlist`/`--sort-queue`), then proceed.
- `cliArgs` adds `listTracksSort string`? Simpler: pass `cli.sortBy` (already in cliArgs) from main.go for both list modes; validation: `sortBySet && !sortPlaylistSet && !sortQueueSet && !listTracksSet && !listTracksJSONSet` errors; `--sort-by` is a modifier (not counted in modeCount), so `--list-tracks --sort-by title --stats` still fails on the two modes.
- Help text and README rows updated.
