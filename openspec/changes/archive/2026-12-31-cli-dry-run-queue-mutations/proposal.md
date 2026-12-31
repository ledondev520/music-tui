# CLI dry-run for remaining queue enqueue modes

## Why
`--dry-run` is supported by every queue write mode except the three enqueue paths (`--queue`, `--import-queue`, `--search-queue`). Scripts that batch queue changes cannot preview them consistently.

## What Changes
- `--queue <path>… --dry-run`, `--import-queue <path> --dry-run` and `--search-queue <query> --dry-run` print `Would queue N tracks` (N = entries that would actually be added after skipping already-queued IDs) and exit 0 without writing the queue.
- Validation, dry-run support set, README and tests updated; error behavior (unknown path for `--queue`, unreadable M3U) stays exit 1 in dry-run.
