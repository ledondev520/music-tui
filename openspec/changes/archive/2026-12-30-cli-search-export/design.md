# Design

- `parseArgsFull`：`--export-out` 校验改为：`*exportOut != "" && *exportPlaylist == "" && !flagProvided(fs, "search")` 时报 `--export-out requires --export-playlist or --search`；`--search` 的冲突列表中移除 `--export-out`（`--export-out` 与 `--search-queue`、`--export-playlist` 等仍冲突）。
- 主流程：`cli.searchQuery != ""` 时若 `cli.exportOut != ""` 调用 `runSearchExport(st, cli.searchQuery, cli.exportOut, ...)`，否则 `runSearchTracks(...)`。
- `runSearchExport` 复用 `runSearchTracks` 的匹配逻辑：抽出 `matchLibraryTracks(tracks, query) []library.Track` 辅助函数，`runSearchTracks` 与 `runSearchExport` 共用；`writeSearchM3U` 调 `library.WriteM3U` 后打印 `Exported N tracks to <path>`（与 `--export-queue` 同格式摘要）。
- 帮助文本更新 `--export-out` 描述为 `output path for --export-playlist or --search`。

## Verification

- `cmd/music-tui/main_test.go`：`--search q --export-out p` 解析成功并导出匹配曲目 M3U（顺序、过滤掉不匹配）、无匹配仅头文件、`--export-out` 单独仍失败、`--search` 与 `--export-playlist` 仍冲突、`--export-out` 与 `--search-queue` 冲突。
- 全套门禁。
