# import-csv-playlists

## 为什么

`--csv` 可以把曲目列表导出为 CSV，但导入侧只认 M3U；用表格工具整理/过滤后的 CSV 列表无法直接导回歌单或队列。

## 改什么

- 新增 `library.ParseTrackListFile(path)`：按扩展名分派，`.csv` 解析导出格式（首行表头，`path` 列或末列作为路径，支持双引号转义与换行；无表头时回退为最后一列），其余按 M3U 解析；`ParseCSVReader` 解析相对路径同样按文件所在目录解析（绝对路径与 URL 原样保留），去重并保持首次出现顺序。
- `--import-playlist`、`--import-all-playlists`（同时接受 `.m3u` 与 `.csv` 文件）、`--import-queue` 与 `--import-queue-next` 改用该分派；`--import-all-playlists` 的命名模板与摘要计数不变。

## 不做

- 不改动导出格式与列顺序；不新增旗标。
