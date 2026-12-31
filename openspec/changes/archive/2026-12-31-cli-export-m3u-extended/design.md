# Design: 导出修饰旗标

## 关键决策
- **`--query` 复用**：现有 `--query` 只允许搭配 `--playlist-add-search`/`--playlist-remove-search`；扩展为也允许搭配 `--export-playlist`。互斥校验改为“`--query` 必须配合三者之一”。筛选在 `GetPlaylistTracks` 之后用 `library.TokenizeSearch` + `library.TrackMatchesTokens` 完成，与 `--search` 语义一致、保持歌单顺序。
- **`--absolute` 实现位置**：在写 M3U 前对 `[]library.Track` 的 `Path` 做副本转换（不修改 store 数据），封装 `absoluteTrackPaths(tracks)` 辅助函数；`WriteM3U` 保持不变，所有 CLI 导出调用点先经过该辅助函数（若 `--absolute`）。TUI 导出不受影响。
- **`--absolute` 允许集合**：需要写出 M3U 的模式集合（`--export-playlist`、`--search` 带 `--export-out`、`--history`、`--top-played`、`--export-queue`、`--export-all-playlists`）。单独或与其他模式同用退出 2。

## 备选方案
- 在 `WriteM3U` 增加参数：会波及 TUI 与库 API，不采用。

## 跨文档
- `openspec/specs/cli-launcher/spec.md` 通过 delta 更新；`README.md` 导出相关表行补充；`CHANGELOG.md` 记录。
