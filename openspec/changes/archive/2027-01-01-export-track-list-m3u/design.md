# 设计

## 决策

- **共享动作 ID**：新增 `actionExportM3U ActionID = "library.export_m3u"`，绑定 `w` 到 `scopeLocalTracks` 与 `scopePlaylistTracks`（均为 groupObject、标签复用 `hint_playlist_export`）。按键在各自的 `OnExtraKeys` 中处理，避免触碰共享 `handleSharedTrackListAction` 的上下文判断。
- **显示顺序与过滤**：本地列表遍历 `0..a.filteredLen()-1`，取 `a.filteredTrack(pos)`，因此遵守格式偏好、搜索过滤与当前排序；歌单曲目遍历 `0..a.playlistViewLen()-1` 取 `a.playlistTrackAt(pos)`（已应用搜索过滤与排序）。导出复用 `cmdExportTracks` 与 `playlistExportedMsg`（状态栏 `Exported to <路径>` / `Export failed: <原因>`）。
- **命名**：本地使用 `T("library_title")`（英文 `Library`、中文 `音乐库`，经 `SanitizeFilename`）；歌单使用 `a.playlistDisplayName(pl)`（收藏歌单映射为 `Favorites`，与歌单列表导出名一致）。

## 备选方案

- 在共享引擎 `handleSharedTrackListAction` 中处理：需要为每个上下文提供导出名回调，改动面更大，不采用。
- 每次生成带时间戳的文件名：与既有 `cmdExportTracks` 命名约定不一致，放弃。

## 文档职责

- 行为契约：`openspec/specs/keybinding-system/spec.md`、`openspec/specs/library-browsing/spec.md`、`openspec/specs/playlist-management/spec.md`。
- 用户文档：`README.md`（生成键位表与功能特性）。
- 变更记录：`CHANGELOG.md`。
