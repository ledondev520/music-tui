## Why

`App.Update`（`internal/tui/update.go`）是唯一允许写入 `App` 状态的地方，覆盖率只有 22.8%。核心消息分支——曲库同步完成（`scanDoneMsg`）、播放结果（`playResultMsg`）、歌单加载/曲目加载、收藏变化、播放歌单、歌词加载与过期丢弃、播放结束、tick 状态清理——缺乏直接测试，回归风险集中在此。

## What Changes

- 新增 `internal/tui/update_test.go` 用 `Update(msg)` 直接驱动各消息分支并断言状态：
  - `scanDoneMsg`：替换曲库并重排过滤索引；播放中曲目仍在库保留光标；播放中曲目被移除时调用停止（nil player 安全）并清除 `currentTrack` 与显示 `track_removed`；`libScanFromReload` 下显示 `loaded_tracks`；`err` 显示 `sync_error`。
  - `lyricsLoadedMsg`：当前曲目匹配时应用歌词并计算 `synced`/`maxTextW`；过期 `trackID` 被丢弃；错误时将 `lines` 清空。
  - `playlistTracksLoadedMsg` / `playlistsLoadedMsg`：更新计数、光标钳制、只替换当前打开的 `playlistID` 曲目列表。
  - `favoriteChangedMsg`：更新 `isFavorite`、显示状态，并在 Favorites 歌单视图触发重载命令。
  - `playlistPlayMsg`：缺失曲目提示、替换 `filteredIdxs` 与光标位置。
  - `playbackEndedMsg`、`playModeChangedMsg`、`retroChangedMsg`、`trackDoneMsg`、`tickMsg` 的状态变化与命令返回。
- 顺带修复 `scanDoneMsg` 在当前曲目被移除时直接调用 `a.player.Stop()` 的 nil player panic，改用已有的 `a.stopPlayer()`。

## Impact

- 能力：行为契约不变；`skip_specs: true`（`stopPlayer` 守卫为内部健壮性修复）。
- 文件：新增 `internal/tui/update_test.go`。
