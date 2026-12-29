## Why

迷你播放器（右侧播放器面板）显示当前歌词行时直接 `styleLyricNormal.Align(lipgloss.Center).Width(w).Render(lyricText)`，没有对超过面板宽度的歌词做截断。lipgloss 的 `Width(w)` 只保证最小宽度，长行会把整行撑开、破坏右侧面板布局（与列表行/其它面板的截断处理不一致）；而完整歌词面板（`renderLyricsScroll`）已对每行调用 `truncate`。

## What Changes

- 新增辅助 `App.currentLyricPreview()` 返回迷你播放器/歌词面板当前应显示的歌词文本（加载中、无歌词、当前行/首行或空）。
- `buildMiniPlayerContent` 使用 `truncate(a.currentLyricPreview(), w)` 后再渲染，保证歌词行不超过面板内宽。
- 新增测试：超长歌词行在迷你播放器中输出宽度不超过面板宽度且不被截断的 ANSI 行不溢出；短行行为不变。
- 更新 `playback-control` 规格「播放页展示」，补充迷你播放器长歌词截断场景。

## Capabilities

- `playback-control`：迷你播放器歌词预览超宽时按面板宽度截断，不撑破布局。

## Impact

- 文件：`internal/tui/render_player_mini.go`、`internal/tui/render_art_lyrics_test.go`。
- 不受影响：歌词加载状态与全屏歌词面板渲染。
