# Design: listening-stats-top-genres

- 曲风标识：`Track.Genre` 经 `library.SanitizeDisplayText` 清理控制字符并 `strings.TrimSpace`；为空则跳过。合并键为小写曲风名（不叠加艺术家），展示名保留首次出现的写法，与专辑排行的合并策略一致。
- 排序：播放次数降序，其次曲风名（小写）升序，再按原写法升序；上限沿用 `ListeningStatsTopLimit`（5）。空结果使用非空空切片，保证 JSON 输出 `[]`。
- 文本输出：`Top genre: <genre>\t<plays>`，位置在 `Top album:` 行之后，使现有输出保持为它的前缀。JSON 字段 `top_genres`，条目字段 `genre`、`plays`。
- TUI：`listeningStatsGenreRows()` 与 `listeningStatsAlbumRows()` 同构；`rowAt` 在专辑区块后渲染 `listening_top_genres` 标题与编号行（标签只显示曲风名，不带艺术家），复用 `renderListeningStatsTopRow` 与 `listeningStatsPlaysLabel`。`listeningStatsTotalRows()` 计入该区块，滚动逻辑随之生效。过滤和时间窗口都通过重新聚合整个结构自动覆盖曲风排行。
- 备选方案：按多值分隔符拆分曲风标签。开销大且不同标签库分隔符不统一，收益有限；本轮逐个标签合并，保持行为可预期。
