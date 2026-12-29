## Why

上一变更让搜索结果与添加曲目结果支持 `PgDn / Ctrl+U` 翻页，但翻页步长沿用了曲目列表的 `trackPageSize()`（`panelInnerH - 2`）。搜索结果展示时标题行被输入框与 footer 替换（占用 3 行），添加曲目面板固定头部占 5 行，两者可见结果行数分别比曲目列表少 1 行和 3 行。翻页步长大于可见高度会导致按一次 `PgDn` 就跳过当前视口底部之外的若干行。

## What Changes

- 新增 `searchPageSize()`（`panelInnerH - 3`）与 `addTracksPageSize()`（`panelInnerH - 5`）计算各自可见结果行数（下限 1）。
- 搜索与添加曲目结果的翻页动作改用对应可见行数作为步长。
- 更新 library-browsing 规格的两个翻页场景：按各自结果区域的可见行数翻页。
- 新增测试：验证两种列表的翻页步长等于其可见行数。

## Capabilities

`library-browsing`：细化搜索/添加结果翻页步长要求。

## Impact

- 代码：`internal/tui/layout.go`、`internal/tui/keys_search.go`、`internal/tui/keys_playlist.go`、`internal/tui/handlers_more_test.go`
- 不影响曲目列表、分组、歌单与队列浮层的翻页（仍用 `trackPageSize()`）。
