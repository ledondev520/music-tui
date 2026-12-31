# Design: 播放历史类 JSON 输出

## 决策

- 字段命名与现有 JSON 输出一致使用 snake_case；艺术家取 `cliTrackArtist`（清除控制字符、艺术家为空回退专辑艺术家），标题取 `DisplayTitle()`，格式取 `Track.Format()`（未知为空串时输出 `"Unknown"`，与 `--stats-json` 一致）。
- 时间字段用 `*string`：已知输出 `time.RFC3339`（UTC），未知输出 `null`，避免零值 `0001-01-01T00:00:00Z` 误导脚本。
- 空结果用 `make([]entry, 0, len(...))` 保证输出 `[]` 而非 `null`。
- 模式计数方式与 `--stats-json` / `--list-playlists-json` 完全一致：加入 `modeCount` 列表并在冲突 `switch` 中显式分支；`--export-out` 校验只允许原有四个配合模式，因此 `--history-json --export-out x` 会先被 `--export-out` 校验拒绝（退出 2）。

## 备选

- 在 `--history` 上加 `--json` 修饰开关：与现有 `--stats-json` / `--list-playlists-json` 风格不一致，弃用。
