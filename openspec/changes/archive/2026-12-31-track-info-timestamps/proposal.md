# Proposal: track-info-timestamps

## Why

曲目信息浮层（`i`）展示标题、艺术家、专辑、年份、格式、时长、路径与播放次数/最近播放相对时间，但不显示曲目的文件修改/添加时间与最近播放的绝对时间。成熟播放器（cmus、ncmpcpp、foobar2000）曲目属性页都会给出添加时间与最近播放的精确时间戳，便于核对库同步与播放历史。`library.Track.AddedAt` 已被扫描/同步写入且 `PlayStat.LastPlayedAt` 是完整时间，可直接展示。

## What Changes

- 曲目信息浮层新增字段行：
  - `Added`（`label_added`）：`t.AddedAt` 非零时以本地时间格式 `2006-01-02 15:04` 显示；零值不显示该行。
  - `Last played` 行在有播放统计时显示相对时间外加绝对时间，格式 `<相对时间> (<2006-01-02 15:04>)`（例如 `2 h ago (2026-01-02 03:04)`），无统计或零值保持不显示。
- 新增 `formatInfoTimestamp(t time.Time) string` 辅助使用 `t.Local().Format("2006-01-02 15:04")`；i18n 新增 `label_added`（EN `Added` / ZH `添加时间`）；不新增时间格式本地化（数字日期通用）。
- 规格：`library-browsing` 补充「曲目信息浮层字段」需求；README 歌词/设置说明与 information golden 刷新（若字段存在）。更新 `track_stats_test.go` 对 `Last played` 文案断言（若依赖旧值）。

## Capabilities

- `library-browsing`

## Impact

- `internal/tui/render_overlays.go`（`renderInfoOverlay` 字段列表与统计行）、`i18n.go`、`internal/tui/track_stats_test.go`/新测试、golden（info.golden 若用例含 AddedAt/统计）。
