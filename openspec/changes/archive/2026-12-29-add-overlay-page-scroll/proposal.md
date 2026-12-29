## Why

帮助浮层（`?`）与曲目信息浮层（`i`）的正文可滚动（`↑/k`、`↓/j` 逐行），但没有按页滚动。帮助浮层在窄终端上内容较长，逐行滚动翻到下方键位说明需要按很多次键；队列浮层与各主列表已支持 `PgDn / Ctrl+D`、`PgUp / Ctrl+U` 按可见高度翻页，帮助/信息浮层缺少同类操作。

## What Changes

- 键位注册表将 `nav.page_down` / `nav.page_up` 加入 `scopeOverlayHelp` 与 `scopeOverlayInfo`。
- `handleOverlayScrollAction` 处理 `actionNavPageDown` / `actionNavPageUp`：分别向下/向上滚动一个浮层可见正文高度（`overlayBodyAvail()`），滚动值在渲染时由现有 clamp 逻辑夹紧到有效范围，向上不越过 0。
- 新增测试：帮助浮层与信息浮层按 PgDn/PgUp（及 Ctrl+D/Ctrl+U）滚动整页，并验证不会滚到负数。
- 更新 `keybinding-system` 规格，补充帮助/信息浮层翻页绑定场景。

## Capabilities

- `keybinding-system`：帮助与信息浮层的翻页动作绑定与行为，与队列浮层一致。

## Impact

- 文件：`internal/tui/keymap.go`、`internal/tui/keys_overlays.go`、测试文件。
- 不受影响：逐行滚动、帮助浮层分区、信息浮层内容渲染与 README 键位表（未收录帮助/信息浮层 scope）。
