# CLI insert tracks at the front of the queue

## Why
The TUI has a "play next" enqueue action (`E`) and playlists can be inserted at the front via `--queue-playlist-next`, but single/imported tracks can only be appended to the persisted queue. Add a front-insert counterpart with `--dry-run`.

## What Changes
- New repeatable `--queue-next <path>` inserts the matching library tracks (parameter order, skipping IDs already queued) at the front of the persisted queue, printing `Queued N tracks`; existing IDs stay in order after the new ones.
- New `--import-queue-next <path>` does the same with the tracks listed in an M3U file (unknown paths skipped silently).
- Both support `--dry-run` (`Would queue N tracks`), are mutually exclusive with every other one-shot mode and with each other (exit 2), and share a new `prependQueueIDs` helper with `--queue-playlist-next`-style dedupe.
