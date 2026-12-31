# Design

- `renderInfoOverlay` 的 `fields` 列表在 `label_year` 之后、`label_track` 之前（或 `label_path` 之前）添加 `row(T("label_added"), formatInfoTimestamp(t.AddedAt))`；`row` 辅助在 value 为空时返回 nil，因此零值 AddedAt 自然不显示（`formatInfoTimestamp` 对零值/`IsZero()` 返回 ""）。
- 统计行 `label_last_played`：`rel := formatRelativePlayedAt(a.infoStats.LastPlayedAt, time.Now(), ActiveLang())`；`abs := formatInfoTimestamp(a.infoStats.LastPlayedAt)`；value 为 `rel + " (" + abs + ")"`（若 abs 为空则仅 rel）。
- `formatInfoTimestamp(t time.Time) string { if t.IsZero() { return "" }; return t.Local().Format("2006-01-02 15:04") }`。
- i18n：`label_added` = "Added" / "添加时间"。
- 现有 `track_stats_test.go` 可能断言 last played 值；运行后按其期望更新或保留子串断言（相对时间前缀仍在）。
- Golden `info.golden` 的 golden app 曲目无 AddedAt 且 `infoStatsTrackID` 为空（无统计），预期不变；运行确认。

## Verification

- 新测试 `info_overlay_timestamps_test.go`：AddedAt 设置时信息浮层含绝对时间；零值不含 `Added` 行；有统计时 `Last played` 含相对与绝对时间；格式函数本地时区；EN/ZH 标签。
- 全套门禁 + golden + `openspec validate --all --strict`。
