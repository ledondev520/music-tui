# Proposal: tui-prune-missing-files

## Why

The CLI can remove library tracks whose files no longer exist on disk
(`--prune-missing`), but the TUI only notices missing files during a
`Ctrl+R` rescan and has no explicit shortcut to prune them from the library
database.  Users who delete files outside music-tui must currently drop to
the CLI or wait for a sync to clear stale rows.

## What Changes

- New action `library.prune_missing` bound to `X` in the local track list
  (`local.tracks`) — the mirror of the queue overlay's `X` prune and the
  playlist list's `X` prune.  It scans the loaded library's files with
  `os.Stat`, deletes the tracks whose path is empty or missing via
  `store.PruneMissing`, and reloads the library tracks (same path as a
  completed rescan), showing `Removed N missing tracks` / `已移除 N 条缺失曲目`
  or `No missing files` / `没有缺失文件` in the status bar.
- When the playing track is pruned, playback stops and per-track state is
  cleared exactly like after a rescan removing the current track.
- Help/README key tables regenerate; tests cover the binding, no-op case and
  the deletion + reload path.
