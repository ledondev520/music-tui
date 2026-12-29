## 1. 分组列表计数列按内容宽度排版

- [x] `internal/tui/render_tab_groups.go`：`renderGroupList` 按当前分组计数文本最宽宽度计算 `rightColW`（下限 10，窄面板下保证中间列至少 4 列）
- 验证：`export PKG_CONFIG_PATH=/tmp/alsa-pc LD_LIBRARY_PATH=/tmp/alsa-root/usr/lib64; go test ./internal/tui -run 'TestGroupList'`

## 2. 规格与回归测试

- [x] `openspec/changes/fit-group-count-column/specs/library-browsing/spec.md`：新增分组视图右侧计数列按内容宽度排版的要求
- [x] `internal/tui/width_test.go`：新增大分组计数行不换行、行宽等于面板内宽的测试
- 验证：`go test ./internal/tui -run 'TestGroupListCountColumnExpandsForLongCounts' && openspec validate fit-group-count-column --strict`
