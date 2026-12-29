## Context

`forwardToInput` 处理 `scopeInputAddTracks` 时先调用 `addInput.Update(msg)`，随后无条件执行 `a.addCursor = 0`。左右方向键、`Home`/`End`、`Ctrl+A/E`、`Ctrl+W` 等按键在查询已为空或光标不移动时不改变输入值，却仍会重置 `addCursor`。

## Decisions

- 与 `Update` 中搜索框转发保持一致：先记录 `before := a.addInput.Value()`，更新后仅当值变化时重置光标；`applyAddFilter()` 自身的边界夹紧仍保留。
- 不改变真正输入/删除字符时的行为（查询变化仍回到首项）。
