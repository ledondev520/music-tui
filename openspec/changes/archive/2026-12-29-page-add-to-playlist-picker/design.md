## 决策

复用现有导航 ActionID（`nav.top`、`nav.bottom`、`nav.page_down`、`nav.page_up`）并加入 `scopeOverlayAddList` 绑定，与队列浮层一致；翻页步长复用 `overlayBodyAvail()`（该浮层 hint 为两行），定位后调用 `keepOvlCursorVisible` 保持选中项在可见正文内。

## 备选方案

- 新增专用 ActionID：与通用导航语义重复。

## 取舍

与现有列表导航保持唯一语义来源，帮助与 README 自动随注册表更新。
