# Design: listening-stats-export-artists-cli

- 新函数 `runListeningStatsExportArtists(st, outPath, query, days, absolute, csv, dryRun, stdout, stderr)` 与 `runListeningStatsExport` 结构相同，只把 `store.ListeningStatsTracks` 换成 `store.ListeningStatsArtistTracks`，复用 `writeTrackList` 与 dry-run 文案。
- `cliArgs` 增加 `listeningStatsExportArtists string`；校验规则与 `--listening-stats-export` 对称：空白路径报错、未提供 `--listening-stats[-json]` 报错、两者同用报错（`--listening-stats-export` 与 `--listening-stats-export-artists` 互斥）。
- 更新 `--csv` 与 `--absolute` 的 `hasTarget`/`m3uMode` 条件允许该旗标；`--dry-run` 允许条件对称补充。
- 备选方案：让 `--listening-stats-export` 接受 `--by artist` 参数 —— 需要解析冲突与额外旗标，独立旗标更直观且与 `--duplicate-report-m3u` 风格一致。
