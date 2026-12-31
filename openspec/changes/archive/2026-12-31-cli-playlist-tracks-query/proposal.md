# Filter playlist track listings with --query

## Why
`--export-playlist` and `--playlist-add-search` accept `--query` to filter by the shared search semantics, but `--playlist-tracks` and `--playlist-tracks-json` always list the whole playlist. Scripts that inspect a subset of a playlist have to post-filter the output.

## What Changes
- `--playlist-tracks <name> --query <q>` and `--playlist-tracks-json <name> --query <q>` filter the listed tracks in playlist order using the shared `--search` semantics (same as `--export-playlist --query`), keeping the existing output shapes and summaries (`<N> tracks` / JSON array of the matching tracks).
- `--query` now pairs with `--playlist-tracks` and `--playlist-tracks-json` in addition to `--export-playlist` / `--playlist-add-search` / `--playlist-remove-search`; blank query still exits 2, unpaired `--query` still exits 2.
