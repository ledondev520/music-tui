## Why

`internal/tui` 覆盖率 61.1%，以下可测试的键位处理与状态路径仍为 0% 或很低：

- `keys_settings.go`（`handleSettingsKey` / `settingsActivateField` / `settingsCommitField` / `settingsMovePrev`）—— 设置面板的语言/格式偏好/图标集切换与文本字段编辑无回归测试；
- `keys_fullscreen.go`（`handleFullscreenKey` / `handleFullscreenAction`）—— 歌词浏览上下边界与行定位；
- `keys_search.go`（`handleSearchAction` 的 Play/Cancel/上下移动）；
- `keys_playlist.go` 的 `handleNameInputAction`、`handleAddTracksAction`（新建/重命名/删除确认与内联添加面板）；
- `queue.go` 的 `enqueueCursor`；
- `marquee.go` 的 `Tick` / `nextColBoundary`。

`NewApp` 已通过上一轮拆出的 `restorePreferences`/`seedLibraryTracks` 覆盖。

## What Changes

- 新增 `internal/tui/keys_handlers_test.go`（或分布在现有测试文件）覆盖上述动作的键位入口、边界与持久化结果。
- 不改生产代码与现有测试断言。

## Impact

- 能力：无行为变化；`skip_specs: true`。
- 文件：`internal/tui/*_test.go`（新增测试文件）。
