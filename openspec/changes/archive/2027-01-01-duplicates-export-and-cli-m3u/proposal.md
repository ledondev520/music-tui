# Proposal: duplicates-export-and-cli-m3u

## Why

The duplicate report (7 overlay and `--duplicate-report`) lists duplicate
groups and lets listeners play, queue, like and inspect the best member, but
there is no way to keep just the best copies as a playlist or to hand the
group list (with each group's best format) to scripts. Mature dedupe tools
(beets `dup`/`-w` moves, MusicBrainz Picard "keep best" exports) let users
materialize the surviving copies as a list before cleaning up the extras.

## What Changes

- `--duplicate-report-m3u <path>`: modifier for `--duplicate-report` /
  `--duplicate-report-json` that writes the best member of every reported
  group (after `--query` and `--limit`) as an extended M3U file (supports
  `--absolute` and `--dry-run`, which prints `Would export N tracks to <path>`).
  Otherwise prints `Exported N tracks to <path>`.
- TUI `duplicates.export_m3u` bound to `w` in the duplicate report overlay:
  exports the best member of every displayed group (following the active `/`
  filter) to `<data dir>/exports/Duplicates.m3u` with the existing
  `cmdExportTracks` flow and status message.
- Help text, README command row and feature row, README key table
  (`go generate`), specs and tests.

## Impact

- `cmd/music-tui/cli_args.go`, `cmd/music-tui/cli_stats.go`,
  `cmd/music-tui/main.go`, `internal/tui/duplicates.go`,
  `internal/tui/keymap.go`, `internal/tui/i18n.go`, `README.md`, tests and
  specs.
