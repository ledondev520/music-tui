# Design: 搜索与添加曲目输入框支持跳转结果首尾

## 关键决策

- **按键选择**：bubbles textinput 默认占用 `ctrl+a/e/f/b/h/d/k/u/w/n/p/v`；终端保留/禁用 `ctrl+s/q/z/i/m/c` 与 `ctrl+[`；`ctrl+r` 为全局重载。`ctrl+g` 与 `ctrl+o` 在输入作用域空闲且终端普遍支持，分别对应跳到首行/末行。
- **复用现有 ActionID**：使用 `nav.top` 与 `nav.bottom`，靠作用域隔离；新增绑定行仅挂在 `scopeInputSearch` 与 `scopeInputAddTracks`，不影响列表视图的 `g`/`G`。
- **处理函数**：在各 `handle*SearchAction` / `handleAddTracksAction` 的 switch 中加 `actionNavTop`（`cursor = 0`）与 `actionNavBottom`（`cursor = viewLen-1`，仅当 `viewLen > 0`），随后调用各自既有的可见性/滚动同步函数（例如 `keepQueueCursorVisible`、`syncPlaylistTrackMarquee`、`syncRowMarquee`）；空结果不改变光标。
- **本地搜索**沿用 `cursorPos`，`filteredLen()` 判断。

## 备选方案

- `home`/`end`：与 textinput 的行首/行尾冲突，放弃。
- 在文本为空时把 `g`/`G` 解释为导航：行为随输入内容变化，不可预期，放弃。
