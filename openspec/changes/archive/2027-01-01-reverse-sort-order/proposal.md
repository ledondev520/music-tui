# reverse-sort-order

## 为什么

曲库、队列、歌单与 CLI 列表都只能升序（或固定方向）排序，想按标题/专辑/年份倒序浏览或导出时需要外部工具再处理。

## 改什么

- 新增布尔旗标 `--sort-desc`（修饰旗标）：把任意基于 `--sort-by` 的列表、导出与队列/歌单排序改为相反方向，适用于 `--list-tracks[-json]`、`--search[-json]`、`--playlist-tracks[-json]`、`--queue-tracks[-json]`、`--list-albums[-json]`、`--list-artists[-json]`、`--list-genres[-json]`、`--list-settings[-json]`、`--list-lyrics-offsets[-json]`、`--list-search-history[-json]`、`--duplicate-report[-json]`、`--missing-files[-json]`、`--export-*`、`--sort-playlist`、`--sort-queue`、`--listening-stats*` 导出等所有支持 `--sort-by` 的模式；缺少 `--sort-by` 时退出 2。
- `sortTracksByField` 与所有 `sortXxxGroups`/`sortSettingsPairs`/`sortLyricsOffsetEntries`/`sortDuplicateGroups`/`sortSearchHistory` 增加逆向开关（通过 `sortDescending(desc, cmp)` 统一把 `< 0` 取反）；TUI 曲库/队列/歌单排序循环之外的状态不改。
- 帮助文本、README 与补全候选同步更新。

## 不做

- 不改变 TUI 排序循环顺序，不持久化方向到设置。
