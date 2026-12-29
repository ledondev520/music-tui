## Context

`render_lyrics.go` 中 `lyricBrowseDecW = 4` 假设 Nerd Font 图标宽 1 列。Plain 模式 `>` 也是 1 列，Emoji `▶` 也是 1 列，但 Plain 兜底图标可能为空或更宽，需要显式宽度计算。若继续按常量 4 排版，图标宽度不同会导致行宽漂移。

## Decisions

- `iconBrowseCursor()`：Nerd Font ``，Emoji `▶`（与 `iconPlaying()` 的单列 emoji 约定一致），Plain `>`。
- `renderBrowseCursorLine` 中左侧装饰由 `iconBrowseCursor()` 动态拼装，宽度用 `strWidth` 计算后用于 `lineW`，不再依赖常量 `lyricBrowseDecW` 作为唯一来源；保留常量只作为 Nerd Font 下的注释基准或在代码中直接内联计算。
- `iconCheck()`：Nerd Font 与 Emoji 都返回单列 `✓`，Plain 返回 `+`（两字符列宽兼容性更好，且与 `✓` 语义一致）。
- 不改变 `iconSetPlain` 下其他已用 `iconWithSpace` 的图标行为。

## Risks / Trade-offs

- Emoji 图标 `▶` 宽度依赖终端；现有 `iconPlaying()` 等同样按单列假设，保持一致。
