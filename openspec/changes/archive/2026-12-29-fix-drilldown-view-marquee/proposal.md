## Why

在 Albums / Artists 分组视图下钻进入某分组的曲目列表后，按 `1`（`library.view_tracks`）会清除下钻并恢复完整曲目列表，但选中行的滚动文本（`mqRow`）没有刷新，仍显示下钻前最后光标所在分组的曲目文本，直到用户移动光标。原因是 `setLibraryView` 先把 `view` 设为 `libraryViewTracks` 再清除 `drilldown`，此时 `a.view == v` 提前返回，跳过了 `syncRowMarquee()`。

## What Changes

- `setLibraryView` 在清除下钻并重新过滤后同步刷新选中行滚动文本，再处理 `view` 未变的提前返回。
- 新增测试：下钻后触发 `library.view_tracks` 恢复完整列表，`mqRow` 文本与当前光标曲目一致。

## Capabilities

无行为契约变化（属于既有「曲库浏览层级」与「播放页展示」等行为的缺陷修复，不改变规格语义），本变更标记 `skip_specs`。

## Impact

- 代码：`internal/tui/keys.go`、`internal/tui/handlers_more_test.go`
- 不影响键位、持久化与渲染布局。
