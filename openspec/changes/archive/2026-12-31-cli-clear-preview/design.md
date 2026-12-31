# Design: 清理类命令行试运行

## 关键决策

- **`--dry-run` 是修饰旗标而非独立模式**：不计入 `modeCount`，与 `--export-out` 同类。解析时若提供 `--dry-run` 但没有任何受支持的清理模式，退出 2 并提示可搭配的模式列表。
- **摘要文案以 `Would ...` 开头且不包含真实运行文案**：避免脚本误把试运行输出当作成功清理；同时保留与真实运行相同的计数口径，便于对比。
- **读取路径复用真实清理的前置查询**：`--clear-queue` 读 `queue_ids` 解析后的 ID 数；`--clear-history` 用 `HistoryCount`；`--clear-stats` 用 `TopPlayedTracks(0)`；`--clear-lyrics-offsets` 用 `SettingsWithPrefix(KeyLyricsOffsetPrefix)`；`--unset-setting` 先 `AllSettings()` 统计存在的键。`--clear-lyrics-cache` 需要在 `CachedProvider` 上新增只读 `CountCache() (int, error)`，与 `ClearCache` 共用目录与 glob 逻辑，避免试运行有副作用。
- **`--unset-setting --dry-run` 行为细节**：空键仍然按原规则报错退出 2；不修改任何设置。

## 备选方案

- 环境变量 `MUSIC_TUI_DRY_RUN=1`：不如显式旗标可发现、可测试，放弃。
