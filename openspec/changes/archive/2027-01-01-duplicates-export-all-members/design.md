# Design: duplicates-export-all-members

- TUI：`duplicatesAllMemberTracks()` 遍历 `duplicatesViewLen()`，对每个 `duplicatesAt(pos)` 依次 append `g.Tracks...`（保持组内原顺序），返回 `[]library.Track`；`duplicates.export_all_m3u`（`W`，groupObject，优先级 35）调用 `a.cmdExportTracks(T("duplicates_all_export_name"), tracks)`，导出文件名取 i18n `duplicates_all_export_name`（EN `Duplicates all`、ZH `全部重复曲目` 或保持英文名以便文件路径稳定：采用 EN `Duplicates all` 与现有 `Duplicates.m3u` 一致，中文仅在键位表展示动作描述）。
- CLI：`--duplicate-report-m3u-all <路径>` 校验与 `--duplicate-report-m3u` 对称：必须与 `--duplicate-report` 或 `--duplicate-report-json` 同用，互斥；`runDuplicateReportM3UAll` 复用 `collectDuplicateGroups` + `filterDuplicateGroups` + `applyLimitGroups`，展平每组 `Tracks` 后 `writeTrackList(outPath, tracks, absolute, csv, "duplicate report all")`，dry-run 打印 `Would export N tracks to <路径>`（N 为全部成员数）。
- 备选方案：复用 `--duplicate-report-m3u` 加 `--by all` 修饰——独立旗标与 `--listening-stats-export-artists` 风格保持一致，避免额外值解析。
- 文档：README 重复曲目功能行与命令行表更新；键位表由 `go generate` 回填。
