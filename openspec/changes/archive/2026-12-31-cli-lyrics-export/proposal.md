# Proposal: 命令行导出本地歌词

## Why

TUI 可以显示歌词，但命令行用户无法检查某首曲目配套的本地歌词文件（`.lrc` / `.srt` / 内嵌 USLT）是否存在、是否同步或内容如何。一次性模式已有 `--track-info` / `--search-json` 等排障手段，补一个只读的本地歌词导出让脚本与排障可复用同一份本地歌词解析链。

## What Changes

- 新增 `--lyrics-export <路径>`：按与 TUI 相同的本地歌词优先级（同目录 `.lrc` → `Lyrics/` → `lyrics/` → `.srt` → 内嵌 USLT）解析并输出歌词：
  - 同步歌词每行 `[MM:SS.CC] 文本`；纯文本逐行输出原文；
  - 最后输出 `<N> lines`（无歌词为 `0 lines`，退出 0）。
- 新增 `--lyrics-export-json <路径>`：输出单个 JSON 对象 `{id, title, artist, path, synced, lines:[{time_ms, text}]}`，无歌词时 `"lines": []`、`synced` 为 false。
- 两者只读、只查本地来源（不读在线缓存、不发网络请求），彼此互斥并与其他所有一次性模式互斥（退出 2）；路径为空白退出 2；路径不在曲库退出 1；歌词文件读取/解析失败退出 1 并输出可读错误。
- 帮助（Settings & data 组）、README、测试、spec delta 更新。

## Impact

- `cmd/music-tui/main.go`（flags、cliArgs、校验、dispatch、`runLyricsExport` / `runLyricsExportJSON`、`formatLyricsTimestamp`）
- `cmd/music-tui/main_test.go`（help 列表）
- 新增 `cmd/music-tui/main_lyrics_export_test.go`
- `README.md`、`CHANGELOG.md`、`openspec/specs/cli-launcher/spec.md`
