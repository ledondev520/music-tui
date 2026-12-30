## 1. 存储层

- [x] 1.1 `store/history.go`: `RecentEntry`、`RecentTrackEntries`；`RecentTracks` 委托；`history_test.go` 覆盖时间戳返回与顺序。

## 2. TUI 状态与渲染

- [x] 2.1 `state.go`/`recent.go`/`update.go`: `recentTimes` 平行切片、`recentLoadedMsg` 条目；清空同步。
- [x] 2.2 `i18n.go` 中英文相对时间键；`render_overlays.go` `renderRecentOverlay` 右对齐时间列；`formatRelativePlayedAt`。

## 3. 测试与文档

- [x] 3.1 `recent_time_test.go`: 各时间档位格式化、渲染含时间、窄宽不溢出、Ascii 无色、零时间不显示；golden 与 README 刷新；CHANGELOG；规格归档。
- [x] 3.2 门禁全套。
