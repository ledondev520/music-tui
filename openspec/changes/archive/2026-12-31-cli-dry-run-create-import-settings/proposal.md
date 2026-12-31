# Dry-run for playlist create/import, save-queue-playlist, set-setting and lyrics-offset

## Why
`--dry-run` covers most write modes, but five remaining mutation modes still write data when previewed: `--create-playlist`, `--import-playlist`, `--import-all-playlists`, `--save-queue-playlist`, `--set-setting` and `--lyrics-offset`. Scripts cannot preview those operations consistently, and the validation rules (reserved name, unique suffix, unknown track paths, unreadable M3U) are worth exercising without touching the database.

## What Changes
- `--create-playlist <name> [--track <path>…] --dry-run` validates the name and track paths, previews the unique playlist name it would create (`Would create playlist <unique> (<N> tracks)` when tracks given, else `Would create playlist <unique>`), and exits 0 without writing.
- `--import-playlist <path> [--import-name <name>] --dry-run` validates the M3U and previews `Would import <N> tracks into <unique>` (resolving the unique name with the reserved-favorites rules), without creating anything.
- `--import-all-playlists <dir> --dry-run` validates every M3U file and previews `Would import <P> playlists (<N> tracks)`.
- `--save-queue-playlist <name> --dry-run` previews `Would save <N> tracks to <unique>` (queue tracks still present in the library counted, unique name resolved with the favorites-avoiding family).
- `--set-setting <key>=<value>… --dry-run` previews `Would set <N> settings` (N = distinct keys after merging, same as the real command).
- `--lyrics-offset <path> --offset-ms <n> --dry-run` validates the track path and previews `Would set lyrics offset for <title> to <±s>s`.
- Runtime validation errors (reserved name, unknown track, unreadable M3U, non-directory, missing track) keep exit 1 and write nothing; `--dry-run` support validation in cli_args.go lists the new sets.
