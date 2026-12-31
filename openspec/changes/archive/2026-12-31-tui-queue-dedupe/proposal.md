# TUI queue dedupe action

## Why
The CLI has `--dedupe-queue` but the TUI queue overlay has no matching in-place dedupe action: users who accidentally queued the same track twice must remove entries one by one (or clear everything). The queue overlay already supports shuffle/sort with 5-second undo, so a dedupe action fits the existing pattern.

## What Changes
- New action `queue.dedupe` bound to `D` in the queue overlay scope (help overlay and README generated key table list it).
- Triggering it removes repeated queue IDs keeping the first occurrence and order (all IDs, dangling included); clears any active queue filter; resets cursor to 0; shows localized transient status `Removed N duplicate tracks from the queue`; no-op with no status when the queue has no duplicates or ≤1 entries.
- The action is undoable within the 5-second queue undo window via `queue.undo_clear` (restores full previous order and cursor), consistent with shuffle/sort.
