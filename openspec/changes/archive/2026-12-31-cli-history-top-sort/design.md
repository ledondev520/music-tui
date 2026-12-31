# Design: 最近播放 / 最常播放命令行排序

## 关键决策

- **不复用 `--sort-by`**：该旗标已是 `--sort-playlist` 的配对参数且有既有取值集合（含 `artist_album`、`added`），复用它会让 `--history --sort-by title` 语义含糊且可能破坏既有冲突检查；改用独立旗标 `--sort-by-field`，并在文档里说明对应关系。
- **排序算法对齐 TUI**：复用 `internal/library` 的比较语义（标题/艺术家/专辑小写 + 清洗控制字符；格式用 `Format()`；年份空值排最后；时长数值比较），在 CLI 包内实现小型比较器表，使用 `sort.SliceStable` 保持默认顺序。避免把 `internal/tui` 的比较器导出成公共 API（CLI 不应依赖 TUI 包）。
- **导出联动**：`--export-out` 与排序同时给出时先排序再写 M3U，顺序与打印一致；未排序时保持原路径完全不变。
- **实现方式**：`runHistory` / `runTopPlayed` 增 `sortField string` 参数（或由 `cliArgs` 传入），空字符串表示默认顺序；共有 `sortTrackEntries` 帮助函数。JSON 变体同样接收排序字段并在映射前排序。

## 备选方案

- 把 TUI 的 `compareTracksByField` 抽到 `internal/library` 供两处调用：改动面更大且 TUI 排序有本地化标签与状态机耦合，本轮不做；若后续字段规则变化再统一。
