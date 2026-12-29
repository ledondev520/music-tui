## Context

`buildMiniPlayerContent` 的 `lyricText` 选择逻辑直接内联在渲染函数中，渲染时没有截断。

## Decisions

- 新增 `currentLyricPreview() string` 集中选择文本，供 `buildMiniPlayerContent` 调用；`truncate(..., w)` 与 `renderLyricsScroll` 使用同一截断函数（ansi 宽度感知），避免多字节/宽字符截断错误。
- 备选：在 `styleLyricNormal` 上设置 `MaxWidth(w)`——lipgloss 对宽字符/ANSI 的截断与 `truncate` 不一致，复用既有工具更统一。

## Risks / Trade-offs

- 截断后超长行显示省略号，与全屏歌词面板一致。
