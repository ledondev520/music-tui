# Design: tui-prune-missing-files

- `internal/tui/keymap.go`: add `actionPruneMissing ActionID = "library.prune_missing"`
  bound to `X` in `scopeLocalTracks` (no conflict: `X` is only bound in
  `scopeOverlayQueue` and `scopePlaylistList`).
  i18n: `hint_prune_missing` already exists ("Prune missing" / "移除缺失");
  new `action_prune_missing` ("Prune missing files from the library" /
  "从曲库移除缺失文件"), `prune_missing_removed` ("Removed %d missing tracks" /
  "已移除 %d 条缺失曲目"), `prune_missing_none` ("No missing files" / "没有缺失文件").
- `internal/tui/context_local.go` `OnExtraKeys`: handle `actionPruneMissing`
  by returning `a.cmdPruneMissingFiles()`.
- `internal/tui/actions_sync.go`: `cmdPruneMissingFiles() tea.Cmd` stats every
  track path in `a.tracks` with `os.Stat`, builds the existing-path set, calls
  `a.st.PruneMissing(existing)` when something is missing, reloads
  `a.st.AllTracks()`, and returns `scanDoneMsg{tracks, statusMsg}` — extend
  `scanDoneMsg` with a `statusMsg string` field so the existing scanDoneMsg
  handler does the full reload (sorting, filtering, stopping playback when
  the current track disappeared); `update.go` sets `a.statusMsg` when
  `msg.statusMsg != ""`.
- Tests: `internal/tui/prune_missing_files_test.go`.
