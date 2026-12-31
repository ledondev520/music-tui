# Proposal: 补齐低覆盖 TUI 播放/歌词/输入/设置辅助函数的测试

## Why
覆盖率报告显示一批行为关键但缺少直接测试的辅助函数：`actions_playback.go` 的 `cmdSeek`（23.1%）、`cmdPlayPrev`（33.3%）、`cmdTogglePause`（40%）、`cmdSeekAndResume`（42.9%）、`nextUntriedCandidate`（42.1%）；`render_cache.go` 的 `syncLyricsActive`（38.5%）；`keys_playlist.go` 的 `handleInputAction`（42.9%）；`keys.go` 的 `cmdQuit`（25%）与 `stopPlayer`（50%）；`actions_settings.go` 的 `applyVolume`（50%）；`icons.go` 的 `iconPlayMode`（50%）；`model.go` 的 `tick`（50%）；`render_overlays.go` 的 `settingsValue`（50%）；`i18n.go` 的 `T`（42.9%，回退路径）与 `context_local.go` 的 `localTrackListCtx`（54.8%）；`playlist_search.go` 的 `applyPlaylistFilter`（59%）；以及 `library.TrackMatchesTokens`、`store.DuplicatePlaylistNamed`、`cmd/music-tui` 的 `runCheckDB` / `runCheckDBJSON` 损坏分支。若这些分支回归（例如 seek 边界夹紧、浏览歌词到期回弹、退出顺序、播放模式图标、命名复制后缀），现有测试无法发现。

## What Changes
- `internal/tui/playback_helpers_test.go`（新文件）：用桩 `beep.StreamSeekCloser` 注入 `audio.Player`（仅测试可写字段）覆盖 `cmdSeek`（向前/后越界夹紧、dur=0 不夹紧、Seek 失败回退当前 Position）、`cmdSeekAndResume`（停止态 Resume 到播放）、`cmdTogglePause`（播放↔暂停切换、nil player 返回 nil）；`cmdPlayPrev`（空列表 nil、首行回绕末行、当前曲不在列表从首行算起、非随机顺序）；`nextUntriedCandidate`（顺序/循环/随机模式跳过已失败曲目、单曲模式与空列表返回 false）；`applyVolume`（带 player 调用 SetVolume）；`stopPlayer`（带 player 调用 Stop 并把状态置为 Stopped）；`cmdQuit`（执行序列先保存会话并停止播放，再返回 `tea.Quit`）。
- `internal/tui/lyrics_active_test.go`（新文件）：`syncLyricsActive` 覆盖带偏移的时间定位、浏览到期后自然换行回弹跟随并复位 `browseCenterIdx`/`browseTicks`/`browseExpired`、同一行不触发回弹。
- `internal/tui/input_action_and_misc_test.go`（新文件）：`handleInputAction` 分派到 `handleSearchAction`（搜索输入过滤）、`handleAddTracksAction`（add-tracks 光标移动）、`handleAddCreateAction`（空名/空选择不提交）、`handleSettingsAction`（编辑态取消丢弃输入）以及未知作用域走 `forwardToInput` 返回 nil；`iconPlayMode` 四种模式及未知值 `?`、emoji 图标集；`settingsValue` 多行值回退 lipgloss；`tick()` 返回非 nil 并产生 `tickMsg`；`T` 在中文缺失键时回退英文、都缺失时返回 key；`localTrackListCtx` 专辑/艺术家钻取标题与空列；`applyPlaylistFilter` 空查询清除过滤并保留选中曲目真实位置、重复查询保留游标、无匹配回退 0。
- `internal/library/search_test.go`：新增 `TrackMatchesTokens` 带/不带预计算 ASCII 标志的路径。
- `internal/store/playlist_test.go`：新增 `DuplicatePlaylistNamed` 显式名称去空白、重名追加 `(2)`/`(3)`、不存在 ID 报错。
- `cmd/music-tui/main_test.go`：损坏库 `runCheckDB` 打印 `Corrupt:` 并退出 1、`runCheckDBJSON` 输出 `"ok":false` 并退出 1、已关闭库返回 stderr 错误并退出 1。
- 无行为变化；`skip_specs: true`。

## Capabilities
无行为变化：仅补充测试。

## Impact
- 仅测试文件；不修改生产代码（`audio.Player` 测试只用 `beep.StreamSeekCloser` 桩经 `PlaySource` 注入，不新增导出接口）。

## Non-Goals
- 不修改任何实现逻辑。
- 不追求 100% 覆盖率，只覆盖缺失的关键分支。
