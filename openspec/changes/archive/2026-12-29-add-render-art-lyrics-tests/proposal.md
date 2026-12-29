## Why

- `renderCoverArt`（`image_render.go`）为 0% 覆盖：纯函数渲染（PNG/GIF/JPEG 解码、contain 缩放、半块字符、居中填充、非法输入返回空串）没有任何回归测试。
- `renderMiniLyrics` / `buildMiniLyricsContent`（右侧歌词面板）为 0% 覆盖：播放器右侧切换歌词模式、无歌词/加载中/同步歌词三种状态与 `currentTrack == nil` 分支没有测试。
- `renderLyricsPlain` 覆盖仅 48%：纯文本歌词的进度滚动与 `total > h` 裁剪分支未测。

## What Changes

- 新增 `internal/tui/render_art_lyrics_test.go`：
  - 用标准库 `image.NewRGBA` + `image/png`/`jpeg`/`gif` 编码生成小图，断言 `renderCoverArt` 输出包含半块字符 `▀`、行宽等于 `maxW`、`maxW<4`/`maxH<2`/空数据/损坏数据返回 `""`；宽图与高图的 letterbox 居中。
  - 构造带 `currentTrack` 的 App，`rightMode = rightPanelLyrics`，分别覆盖 `lyricsLoading`、无歌词、有同步歌词三种路径，以及无曲目空闲态；断言返回非空且包含预期占位文案/行内容。
  - `renderLyricsPlain`：`total > h` 且不同播放进度下首行滚动偏移变化、短歌词不滚动且补齐行数。
- 不改生产代码。

## Impact

- 能力：无行为变化；`skip_specs: true`。
- 文件：新增 `internal/tui/render_art_lyrics_test.go`。
