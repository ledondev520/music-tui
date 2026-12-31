# CLI playlist reorder and queue dedupe

## Why
Every TUI reorder/dedupe action should have a scriptable one-shot CLI counterpart. Today playlists can be sorted or shuffled but not moved to an explicit position, and the persisted queue can be shuffled/sorted but not deduplicated while the TUI enqueue path silently skips duplicates.

## What Changes
- New `--move-playlist <name> --to-position <n>` moves a user playlist to the zero-based position `n` among the non-Favorites playlists (clamped to bounds) using the shared playlist order semantics; prints `Moved <name> to position <n>` (1-based), supports `--dry-run` (`Would move <name> to position <n>`).
- New `--dedupe-queue` removes duplicate queue IDs (keeping the first occurrence of each, order preserved; dangling IDs kept as-is) and prints `Removed N duplicate tracks from the queue`; supports `--dry-run`; `--queue-tracks` and `--queue-json` summaries stay unchanged.
