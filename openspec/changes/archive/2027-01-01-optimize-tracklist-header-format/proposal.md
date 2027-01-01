## Why

The allocation profile of `BenchmarkViewNormal10K` (200k frames) showed the track-list header duration annotation (`fmt.Sprintf(T("track_list_total_duration"), label)` plus `strWidth` on the fresh string) as the single largest per-frame allocator inside `renderSharedTrackList`: 229k objects and ~492k the format work alone, contributing 3 of the view's 15 allocations per frame.

## What Changes

- Add `writeQueueTotalDuration` and `queueTotalDurationWidth` so the queue/playlist total duration can be written into an existing builder and measured without building a temporary string.
- Add `writeTrackListDurationLabel` that fills the localized `track_list_total_duration` template directly (single-`%s` fast path; any other template falls back to `fmt.Sprintf` for identical output) and returns the annotation width.
- `renderSharedTrackList` uses the new writer for its header total-duration annotation; output stays byte-identical for every profile and template.

## Capabilities

- `app-shell`: track-list header annotation rendering equivalence.

## Impact

- `internal/tui/render_overlays.go`, `internal/tui/render_tracklist_shared.go`, tests.
- Steady-state `BenchmarkViewNormal10K`: allocations per frame 15 → 12, bytes per frame ~36.0 KB → ~36.0 KB (−43 B).

## Non-Goals

- No visual or semantic change to the header.
