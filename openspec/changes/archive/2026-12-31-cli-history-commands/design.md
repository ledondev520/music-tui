# Design

- `cliArgs` 新增 `history bool`、`topPlayed bool`。
- 参数解析：`historySet := flagProvided(fs, "history")`、`topPlayedSet := flagProvided(fs, "top-played")`。`--export-out` 校验改为：有值时必须配合 `--export-playlist`、`--search`、`--history` 或 `--top-played` 之一（`searchProvided || historySet || topPlayedSet || *exportPlaylist != ""`），否则输出 `music-tui: --export-out requires --export-playlist, --search, --history or --top-played` 并退出 2。`historySet && topPlayedSet` 输出 `music-tui: --history cannot be combined with --top-played` 退出 2。二者计入 `modeCount`，冲突提示 switch 增加两分支（`--history cannot be combined with other modes` / `--top-played cannot be combined with other modes`）。
- `runHistory(st, outPath, stdout, stderr)`：`st.RecentTrackEntries(0)`；若 `outPath != ""`，收集 `Track` 并 `library.WriteM3U(outPath, tracks)`，打印 `Exported N tracks to <path>`；否则逐行打印 `artist\tTitle\tpath\tplayedAt`，未设置时间打印 `-`，`playedAt` 用 `Format(time.RFC3339)`（UTC）。末行 `fmt.Sprintf("%d history entries", len(entries))`。
- `runTopPlayed(st, outPath, stdout, stderr)`：`st.TopPlayedTracks(0)`；导出同 `runHistory`；打印行 `artist\tTitle\tpath\tcount`（`fmt.Sprintf("%d", e.PlayCount)`），末行 `<N> tracks`。
- 输出格式辅助 `cliTrackArtist(t)` 复用 `runSearchTracks` 的艺术家回退与 `SanitizeDisplayText` 规则（抽小函数，`runSearchTracks` 同步改用）。
- 无历史/无统计：列表模式打印 `0 history entries` / `0 tracks` 退出 0；导出模式写出仅含 `#EXTM3U` 头的文件并打印 `Exported 0 tracks to <path>`。
- 读取失败输出 `music-tui: history: ...` / `music-tui: top played: ...` 并返回 1。
- README 功能表歌单/播放统计行补充 CLI 说明；帮助文本新增 `--history`、`--top-played` 两行。

## Verification

- `cmd/music-tui/main_test.go`：解析成功/冲突/`--export-out` 组合/帮助文本；`runHistory` 打印与空历史、导出 M3U；`runTopPlayed` 打印排序与空统计、导出 M3U。
- 全套门禁 + `openspec validate --all --strict`。
