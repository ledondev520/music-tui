# export-skip-unchanged

## 为什么

`--export-out` / 导出命令每次都会重写文件并打印 `Exported N tracks to <path>`，即使目标文件内容与将要导出的内容逐字节相同；定时脚本或自动化同步无法区分「有变化」与「无变化」，还会无谓刷新文件修改时间。

## 改什么

- 所有借助 `writeTrackList` / `writeTracksCSV` / `writeM3U` 写出的单文件导出（`--export-playlist`、`--playlist-tracks`、`--list-tracks`、`--search`、`--history`、`--top-played`、`--missing-files`、`--export-queue`、`--list-favorites` 等）在目标文件已存在且内容与待写内容逐字节相同时跳过写入，打印 `Unchanged <path> (N tracks)`（仍保留原有计数），并在 `--dry-run` 下保持原有 `Would export ...` 输出不变。
- 多个路径共用同一逻辑：`writeTrackList` / `writeTracksCSV` 返回 `(unchanged bool, err error)`，新增 `writeM3U` 的相同判定；调用方据此选择摘要文案。
- 不改变写出内容与 CSV/M3U 格式；写入原子性保持现有实现。

## 不做

- 不改变 `--export-all-playlists` / `--export-albums` 等按目录批量导出（已跳过相同文件）；不新增旗标。
