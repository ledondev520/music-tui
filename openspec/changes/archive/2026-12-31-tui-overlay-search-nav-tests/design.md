# Design: 补齐浮层搜索输入导航的测试

## 关键决策

- 先读现有 `keys_search.go`、`queue_search_test.go`、`recent_search_test.go`、`top_played_test.go` 的测试辅助（如何构造浮层搜索态 `activeOvl`、`qQuery`/`rQuery`/`tpQuery`、`searchInput.Focus()`、过滤数组等），沿用相同构造方式直接调用 `handle*SearchAction(actionID, tea.KeyMsg{})`。
- 分页步长通过 `a.overlayBodyAvail()` 动态计算而非硬编码，避免终端尺寸变化导致断言脆弱。
- 断言状态与视图长度、光标索引以及 `activeOvl` 回到浮层本身。

## 备选方案

- 通过完整 `Update(msg)` 发送按键：部分导航动作在搜索输入焦点下会先被 textinput 拦截或需要焦点状态，直接调用 action 处理函数更稳定，符合现有测试风格（查看后决定）。
