# tui-sort-direction

## 为什么

TUI 的曲库、队列与歌单排序（`o`）只按固定方向循环；用户想在同一种排序字段上快速倒序（例如标题 Z→A、最近添加最旧在前）时只能借助 CLI 的 `--sort-desc` 导出，不能在界面中浏览。

## 改什么

- 新增 `library.SortTracksDesc(tracks, order)`：与 `SortTracks` 使用同一排序键与并列回退规则，但主键方向取反（空年份/空流派/零添加时间仍排在最后；并列仍回退到艺术家/专辑默认顺序）；`SortTracks` 行为不变。
- 队列浮层（`4`）与歌单曲目层新增 `O`（`queue.sort_desc` / `playlist.sort_desc`）：切换当前 `o` 排序字段的倒序/正序开关并立即重排，显示 `Sort order: asc/desc` 瞬态提示；已存在的 `o` 排序撤销（5 秒内 `u`）同样恢复方向。默认正序。
- 曲库本地列表同样新增 `O`（`library.sort_desc`）：切换曲库当前排序字段的倒序状态并持久化到 `sort_desc`（`1` 开 / 其余关），重启后恢复；状态栏显示与 `o` 一致的 `Sort: <label>` 加倒序后缀（`↓`）。
- 帮助浮层与 README 生成键位表列出这三个绑定。

## 不做

- 不改 CLI（已有 `--sort-desc`）；不改变按文件夹扫描或分组视图的构建顺序。
