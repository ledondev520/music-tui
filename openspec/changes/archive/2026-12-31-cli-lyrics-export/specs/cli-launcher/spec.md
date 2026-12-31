## ADDED Requirements

### Requirement: 本地歌词导出命令行

命令行 SHALL 支持 `--lyrics-export <路径>`：按清理后的路径查找曲库曲目，使用与 TUI 相同的本地歌词来源顺序（同目录 `.lrc`、`Lyrics/`、`lyrics/`、`.srt`、内嵌 USLT）解析歌词，只读且不访问在线来源或歌词缓存。同步歌词（任一行时间大于 0）每行输出 `[MM:SS.CC] 文本`，纯文本逐行输出原文，最后输出 `<N> lines`（无歌词仅输出 `0 lines`）并退出 0。路径为空白或与其他一次性模式同时提供时退出 2；路径不在曲库或歌词解析失败时输出可读错误并以 1 退出。帮助输出 SHALL 列出该选项。

#### Scenario: 导出同步歌词

- **WHEN** 曲目 `/m/a.mp3` 同目录存在 `a.lrc`，内容为 `[00:01.50]First` 与 `[01:02.00]Second`，用户运行 `music-tui --lyrics-export /m/a.mp3`
- **THEN** 标准输出依次打印 `[00:01.50] First`、`[01:02.00] Second` 与 `2 lines` 并退出 0

#### Scenario: 纯文本与无歌词

- **WHEN** 歌词文件只有纯文本行，运行 `--lyrics-export`
- **THEN** 逐行输出原文后打印 `<N> lines` 并退出 0
- **WHEN** 曲目没有任何本地歌词
- **THEN** 只打印 `0 lines` 并退出 0

#### Scenario: 错误与互斥

- **WHEN** 路径不在曲库时运行 `--lyrics-export /m/missing.mp3`
- **THEN** 标准错误输出可读错误并退出 1
- **WHEN** 路径为空白或同时传入 `--lyrics-export-json`、`--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 本地歌词导出 JSON 命令行

命令行 SHALL 支持 `--lyrics-export-json <路径>`：输出单个 JSON 对象，含 `id`、`title`、`artist`（清理控制字符、为空回退专辑艺术家）、`path`、`synced`（任一行时间大于 0 为 true）与 `lines`（每项 `time_ms` 与 `text`；无歌词为 `[]`）。路径为空白或与其他一次性模式同时提供时退出 2；路径不在曲库或解析失败时退出 1；只读且不访问在线来源或歌词缓存。

#### Scenario: 导出同步歌词 JSON

- **WHEN** 同一同步歌词曲目运行 `music-tui --lyrics-export-json /m/a.mp3`
- **THEN** 输出可解析 JSON，`synced` 为 true，`lines[0]` 为 `{"time_ms":1500,"text":"First"}`，退出 0

#### Scenario: 无歌词 JSON 与错误

- **WHEN** 曲目没有本地歌词时运行 `--lyrics-export-json`
- **THEN** 输出 `"synced": false` 且 `"lines": []` 并退出 0
- **WHEN** 路径不在曲库
- **THEN** 标准错误输出可读错误并退出 1
