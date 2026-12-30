## 1. 徽标辅助

- [x] 1.1 `lyrics_offset.go`: `formatLyricsOffsetBadge`、`lyricsOffsetBadgeVisible`；单测。

## 2. 渲染

- [x] 2.1 `render_statusbar.go`: 直接与 quantized 路径追加偏移徽标，宽度预算同步。
- [x] 2.2 `render_lyrics.go`: 全屏歌词标题行追加徽标（clip 到内宽）。

## 3. 测试与文档

- [x] 3.1 `lyrics_offset_badge_test.go`；规格、CHANGELOG；门禁全套与归档。
