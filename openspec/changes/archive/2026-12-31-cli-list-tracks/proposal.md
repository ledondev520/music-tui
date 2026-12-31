# CLI list the whole library

## Why
Scripts can list playlists (`--list-playlists`) and playlist tracks (`--playlist-tracks`) but not the full library as a plain list; the only full-library text output is `--search` with a query. Add a straightforward listing mode mirroring the existing listing conventions, with text and JSON output and optional M3U export.

## What Changes
- New `--list-tracks`: prints every library track in library order as `artist<TAB>title<TAB>path` lines followed by `<N> tracks`.
- New `--list-tracks-json`: prints the same tracks as a JSON array using the `--playlist-tracks-json` track shape (`[]` when empty).
- `--list-tracks --export-out <path>` writes the full library as an M3U file (`Exported N tracks to <path>`), honouring `--absolute`, matching `--search --export-out`.
- All read-only, mutually exclusive with every other one-shot mode (exit 2).
