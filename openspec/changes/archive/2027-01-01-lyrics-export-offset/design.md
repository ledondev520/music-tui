# 设计

- `cmd/music-tui/cli_lyrics.go`：`runLyricsExport` 在加载歌词后读取 `st.GetSetting(store.KeyLyricsOffsetPrefix + t.ID)`，解析 int64（失败为 0），钳制到 ±30000 与 `runLyricsOffset` 一致。
- 文本模式：`shift := time.Duration(offsetMs) * time.Millisecond`，同步行显示 `formatLyricsTimestamp(max(0, lines[i].Time+shift))`；纯文本模式不变。
- JSON：`lyricsExportJSON` 增加 `OffsetMs int64 \`json:"offset_ms"\``；`lyricsExportLine.TimeMS = max(0, (line.Time+shift).Milliseconds())`。
- 帮助：`--lyrics-export-json` 改为 `print the local lyrics for a track path as JSON and exit (applies the saved lyrics offset)`；`--lyrics-export` 说明加 `(applies the saved lyrics offset)`。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` 命令行表。
- 变更记录：`CHANGELOG.md`。
