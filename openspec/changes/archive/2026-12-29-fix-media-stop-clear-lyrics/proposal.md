## Why

`global.media_stop`（F8）只做 `saveSession`、`stopPlayer`、`currentTrack = nil`，没有清除当前曲目的歌词、`isFavorite`、`activeIdx` 与 `lyricsLoading`：

- 停止后界面虽显示「No track selected」，但再次播放另一首曲目之前 `lines`/`synced` 仍是旧曲目数据；若在全屏歌词或右侧面板残留最后一行高亮，与「停止后界面不再显示正在播放的曲目」不符；
- `scanDoneMsg` 移除当前曲目分支（`track_removed`）与 `playbackEndedMsg` 也不同程度残留 `lines`/`isFavorite`（`playbackEndedMsg` 清 `isFavorite`，其余不清）。

`playResultMsg` 与 `scanDoneMsg` 已有统一的清理模式（`lines=nil`、`activeIdx=-1`、`trackID=""`、`synced=false`、`maxTextW=0`、`lyricsLoading=false`、`browseCenterIdx=-1`），停止路径缺失同一套清理。

## What Changes

- 抽取 `App.clearLyricsState()` 复位歌词与高亮状态；在 `media_stop`、`scanDoneMsg` 当前曲目被移除、`playbackEndedMsg` 三个停止路径调用，并同步清 `isFavorite`。
- 新增测试覆盖 `media_stop` 后 `currentTrack == nil` 且歌词/收藏/浏览状态清空、`scanDoneMsg` 移除当前曲目后歌词清空。
- 更新 `playback-control` 规格「媒体停止」场景。

## Capabilities

- `playback-control`：媒体停止与会话结束时清理曲目相关播放展示状态。

## Impact

- 文件：`internal/tui/state.go`/`internal/tui/update.go`/`internal/tui/actions_settings.go`（或合适位置新增辅助函数）、`internal/tui/update_test.go`/`internal/tui/quality_test.go`、`openspec/specs/playback-control/spec.md`（通过 delta）。
- 不受影响：`playResultMsg` 的切歌清理顺序、队列内容、播放模式与音量。
