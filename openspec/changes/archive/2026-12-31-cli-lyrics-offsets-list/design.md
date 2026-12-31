# Design: 列出已保存的歌词偏移

## 决策

- `Store.SettingsWithPrefix(prefix)` 用与 `ClearSettingsWithPrefix` 相同的 LIKE 转义规则（`\`、`%`、`_`）查询键以 prefix 开头的设置并返回 map；空 prefix 返回错误保持对称。
- CLI 侧读取 `lyrics_offset.` 前缀设置，去掉前缀得到 trackID，用 `AllTracks` 建立 ID→曲目映射；文本模式仅输出在曲库中的曲目（孤立键跳过，汇总 N 为输出行数，保证与 TUI/设置中可用的偏移一致）；JSON 模式保留孤立键（`path: null`），便于诊断与迁移，并包含所有键（含孤立）以完整反映持久化状态。`offset_ms` 用 `strconv.ParseInt` 解析，非法值按 0 输出且不报错（与 TUI 恢复时夹紧/回退 0 一致）。
- 文本秒数列复用 `%+.1f` 格式（与 `--lyrics-offset` 的 `%+.1fs` 一致）；输出排序按 path 升序，孤立键（JSON）按 track_id 升序排在最后。

## 备选

- 仅文本输出：JSON 与现有其它 `-json` 命令保持一致，一并提供。
