## Context

`loadLocalLyricsForCLI(st, path, stderr)` 按路径解析曲库曲目并加载本地歌词（相邻文件优先、再内嵌 USLT），不触网不写缓存；`savedLyricsOffsetMs(st, trackID)` 读取已保存偏移（±30000ms 夹紧）；`formatLyricsTimestamp(d)` 格式化 `MM:SS.CC`。批量导出目录模式参考 `runExportAllPlaylists` / `writeGroupExportDir`（同内容跳过、重名 `-N` 后缀）。

## Decisions

1. **旗标**：`--export-all-lyrics` 是独立模式（布尔），不依赖 `--export-out`；可配合 `--export-dir <dir>`（缺省 `exportGroupsDir("")` 与其它批量导出一致？为独立行为，缺省用 `defaultLyricsExportDir()` = `<data dir>/lyrics-export`），`--query` 过滤曲目（共享搜索语义）、`--limit` 截断、`--dry-run` 预览。与其它模式组合退出 2（沿用 modeCount）。
2. **文件名**：`<artist> - <title>`，艺术家缺失时仅标题；`library.SanitizeFilename`；同步歌词扩展名 `.lrc`，纯文本 `.txt`；已存在同名不同内容用 `uniqueLyricsExportPath` 追加 `-2` 后缀；已存在同内容跳过写入（仍计入导出计数）。
3. **内容**：同步歌词每行 `[MM:SS.CC] text`（时间戳加保存偏移并夹紧到 ≥0，与 `--lyrics-export` 文本一致）；纯文本每行 `text`；结尾 `\n`。
4. **计数**：`exported` = 写出/跳过的歌词文件数；`skipped` = 曲库中（经过 query/limit 后）没有本地歌词或加载失败的曲目数。摘要单行。
5. **dry-run**：不创建目录不写文件，仅打印计数摘要（需要先加载本地歌词判断哪些曲目有歌词；本地加载只读文件与标签）。
6. **测试**：seed 曲库中一首带相邻 `.lrc`（含基准时间与保存偏移）、一首仅内嵌？简化：一首带 `.lrc`，一首无歌词；另测纯文本 `.txt`、`--dry-run`、`--query`、`--limit`、同内容跳过不更新 mtime、重名 `-2`。
