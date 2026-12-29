## 1. 修复下钻态切换视图的滚动文本刷新

- [x] `internal/tui/keys.go`：`setLibraryView` 清除 `drilldown` 后同步调用 `syncRowMarquee()`
- 验证：`export PKG_CONFIG_PATH=/tmp/alsa-pc LD_LIBRARY_PATH=/tmp/alsa-root/usr/lib64; go test ./internal/tui -run TestGroupKeyNavigationAndDrilldown`

## 2. 回归测试

- [x] `internal/tui/handlers_more_test.go`：新增下钻后按 `1` 恢复完整列表并校验 `mqRow` 文本的测试
- 验证：`go test ./internal/tui -run 'TestViewTracksAfterDrilldownRefreshesRowMarquee'`
