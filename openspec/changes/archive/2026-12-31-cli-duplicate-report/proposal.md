# Proposal: 命令行报告曲库内重复曲目

## Why

歌单去重（`--dedupe-playlist` / `--dedupe-all-playlists`）能清理单个歌单，但用户无法直接查看整个曲库中哪些曲目按“同一歌曲”身份重复（例如同一专辑同时存有 MP3 与 FLAC 版本、或不同目录的同一文件）。成熟音乐管理器（beets `duplicates`、Lidarr 的 duplicate detection）都提供只读的重复报告，供用户清理曲库或导出后归档。命令行已有歌单去重所使用的身份规则（小写 艺术家/专辑/标题）与音质排序，可直接复用。

## What Changes

- 新增 `--duplicate-report`（文本）与 `--duplicate-report-json`（JSON）只读模式：扫描曲库全部曲目，按与歌单去重相同的歌曲身份（小写 显示艺术家、专辑、标题）分组，仅输出含 2 条及以上曲目的组。
- 文本输出每组一行：`<artist><TAB><album><TAB><title><TAB><count><TAB><best format>`，组按艺术家、专辑、标题升序排序，最后打印 `<N> duplicate groups`（无重复打印 `0 duplicate groups`）。`best format` 为组内音质最高曲目的格式（同音质取先出现者）。
- JSON 输出数组（无重复 `[]`），每项 `{artist, album, title, best_format, tracks: [{id, artist, title, album, path, format, duration_ms, size_bytes}]}`，tracks 按库默认顺序排列；组排序同文本。
- 两个模式互斥、与其他一次性模式互斥（退出 2）；只读不修改任何数据。

## Capabilities

- `cli-launcher`: 新增重复曲目报告命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不自动删除重复文件，也不修改歌单。
- 不按音频指纹识别重复（仅元数据身份）。
