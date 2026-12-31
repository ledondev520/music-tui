# CLI remove single history entries

## Why
The TUI recent overlay lets users remove one track from the play history (`x`), but scripts only have `--clear-history` for the whole list. Add a targeted one-shot mode mirroring the TUI removal.

## What Changes
- New repeatable `--remove-history <path>` removes the given track paths from the persisted play history (first matching library track per cleaned path; unknown or not-in-history paths skipped silently), prints `Removed N history entries`, supports `--dry-run` (`Would remove N history entries`), and is mutually exclusive with every other one-shot mode (exit 2).
