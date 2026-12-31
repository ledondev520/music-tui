## Context

`internal/lyrics` 提供 `LocalLRCProvider.Fetch(ctx, track)`（本地文件 + USLT）以及 `Line{Time, Text}`。TUI 判定同步歌词的规则是「任一行 Time > 0」。时间格式在 TUI 中为 `mm:ss`（`formatTimePair`），歌词导出需要 `MM:SS.CC` 才能区分毫秒级时间标签。

## Goals / Non-Goals

- 复用 `LocalLRCProvider` 与 `lookupTrackByPath`，保持与 TUI 本地歌词来源顺序一致。
- 不接入在线来源、不读写歌词缓存；不改 TUI。

## Decisions

- `runLyricsExport(st, path, asJSON, stdout, stderr) int`：
  - `lookupTrackByPath` 找不到 → 退出 1。
  - `lines, err := (lyrics.LocalLRCProvider{}).Fetch(context.Background(), t)`；err 非 nil → 写 stderr 退出 1。
  - `synced`：任一行 `Time > 0`。
  - 文本：`synced` 时每行 `fmt.Fprintf(stdout, "[%s] %s\n", formatLyricsTimestamp(l.Time), l.Text)`；否则每行 `l.Text`；末尾 `fmt.Fprintf(stdout, "%d lines\n", len(lines))`。空歌词只打印 `0 lines`。
  - JSON：结构体 `lyricsExportJSON{ID, Title, Artist, Path, Synced, Lines []lyricsLineJSON}`，`lines` 用 `make(..., 0, len(lines))` 保证 `[]`；`Artist` 用 `cliTrackArtist`，`Title` 用 `DisplayTitle`；`time_ms` 为 `l.Time.Milliseconds()`。
- `formatLyricsTimestamp(d time.Duration) string`：负值夹 0；`total := d / 10ms` → `cs := total%100`、`s := (total/100)%60`、`m := total/6000`；`fmt.Sprintf("%02d:%02d.%02d", m, s, cs)`。
- 校验：`lyricsExportSet` / `lyricsExportJSONSet`；空白 `--lyrics-export requires a track path`；计入 `modeCount`；互斥 switch 增加 case；`cliArgs` 字段 `lyricsExport`, `lyricsExportJSON`；dispatch 放在 `lyricsOffset` 附近。
- 帮助放在 Settings & data 组 `--lyrics-offset` 附近，README 设置与数据表新增行。
