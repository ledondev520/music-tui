# Design: 歌单随机重排命令行

## 决策

- 直接复用 `Store.ShufflePlaylist`（与 TUI `playlist.shuffle` 相同的算法与事务写入），保证 CLI 与 TUI 语义一致；计数与显示名沿用 `runSortPlaylist` 的 `pl.Name`（favorites 输出 `Favorites` 由 `pl.Name` 为空处理时回退显示名，与 dedupe 的 display 逻辑一致取 `Favorites`）。
- 模式计数方式与其它 `--*-playlist` 命令一致：加入 `modeCount` 并显式冲突分支；空白名称退出 2，未知歌单退出 1。
- 输出格式 `Shuffled N tracks in <名称>` 与 `Sorted N tracks in <名称> by <字段>` 对齐。

## 备选

- 在 `--sort-playlist` 增加 `--sort-by random`：随机不是排序字段且会污染 `validSortByField` 的稳定语义，弃用。
