## Why

`--lyrics-export <path>` / `--lyrics-export-json <path>` 一次只能导出单曲的本地歌词并应用已保存的歌词偏移，但用户常想把整个曲库（或歌单 / 查询过滤后的结果）的歌词批量导出到目录（例如备份、交给 KTV/字幕工具或批量审校）。现有 `--export-all-playlists` / `--export-albums` / `--export-artists` / `--export-genres` 已形成“批量导出到 `--export-dir`”的模式，歌词缺少对应的批量导出模式。新增 `--export-all-lyrics`（配合 `--export-dir`、`--query`、`--limit`、`--dry-run`），为每首能加载本地歌词的曲目写出 `<安全文件名>.lrc`（同步歌词，应用已保存偏移）或 `.txt`（纯文本歌词），跳过无本地歌词的曲目并在摘要中报告数量；同内容文件跳过写入（与单文件导出规则一致）。

## What Changes

- `cmd/music-tui/cli_args.go`：新增 `--export-all-lyrics` 布尔模式旗标（归入“歌单与导出”或新增到 settings & data 组的 `--export-*` 行）、帮助行；`--export-dir` 允许列表加入该模式；`--query` / `--limit` / `--dry-run` 允许列表加入；模式计数与冲突提示。
- `cmd/music-tui/cli_lyrics.go`：`runExportAllLyrics(st, dir, query string, limit int, dryRun bool, stdout, stderr io.Writer) int`：
  - 路径优先：按 `dir` 写出每个曲目的歌词文件，文件名 `<artist> - <title>`（`library.SanitizeFilename`），同步歌词写 LRC 时间戳（应用保存的 `offset`，与 `--lyrics-export` 一致），纯文本写 `.txt`；同名冲突追加 `-2`、`-3` 后缀。
  - 无本地歌词的曲目跳过并计数；摘要：`Exported <N> lyrics files to <dir> (skipped <M> tracks without lyrics)`；`--dry-run` 打印 `Would export <N> lyrics files to <dir> (skipped <M> tracks without lyrics)`。
  - 目标文件已存在且内容字节相同则跳过写入（不改变 mtime）。
- 文档与测试：README 命令行行、CHANGELOG；`cmd/music-tui/main_lyrics_export_all_test.go`。

## Impact

- Affected specs: cli-launcher, lyrics-providers
- Affected code: cmd/music-tui/cli_args.go, cmd/music-tui/cli_lyrics.go, cmd/music-tui/main.go, cmd/music-tui/main_test.go
