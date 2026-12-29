## Why

在 Albums / Artists 分组视图按 `/`（`library.search`）打开搜索时，`view` 仍为分组视图，画面继续渲染分组列表，用户看不到搜索输入框与 footer，直到键入第一个字符才切换为平铺结果视图。这使 `/` 看起来没有反应，也违背「搜索始终作用于曲目」的即时反馈预期。

## What Changes

- 触发 `library.search` 时若当前为非平铺视图（分组视图或下钻），立即切换到平铺曲目视图（复用 `syncSearchLibraryView(true)`），使搜索输入行与输入态 footer 立刻可见；取消或清空搜索后仍按既有逻辑恢复原视图/下钻。
- 更新 library-browsing 规格：「分组视图发起搜索并恢复视图」要求搜索打开即切换到平铺结果视图。
- 新增测试：分组视图按 `/` 后立即可渲染出搜索输入行，`Esc` 后恢复分组视图。

## Capabilities

`library-browsing`：明确触发 `library.search` 时立即进入平铺结果视图。

## Impact

- 代码：`internal/tui/keys.go`、`internal/tui/handlers_more_test.go`
- 不影响平铺视图下的搜索打开行为（`syncSearchLibraryView(true)` 对 tracks 视图是 no-op 的视图状态）。
