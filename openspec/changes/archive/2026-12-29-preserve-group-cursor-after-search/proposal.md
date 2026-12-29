## Why

在 Albums / Artists 分组视图中选中某个分组后按 `/` 搜索，取消搜索恢复分组视图时 `syncSearchLibraryView(false)` 会把 `groupCursor` 重置为 0。用户原本选中的分组丢失，需重新移动到原分组；成熟播放器在搜索取消后会保留离开前的列表位置。

## What Changes

- `syncSearchLibraryView(false)` 恢复分组视图时保留 `groupCursor`，不再重置为首项；分组重建后光标越界时由现有夹紧逻辑处理。
- 更新 library-browsing 规格：分组视图搜索取消后保留原分组光标。
- 新增测试：选中第 2 个分组后搜索并取消，分组光标仍指向第 2 个分组。

## Capabilities

`library-browsing`：补充分组视图搜索恢复时的光标保留要求。

## Impact

- 代码：`internal/tui/groups.go`、`internal/tui/handlers_more_test.go`
- 不影响视图切换、搜索语义与分组构建。
