## Context

`getCoverArt` 需要 `currentTrack`；渲染 `renderCoverArt` 已由上一轮测试验证。测试可复用 `testImageBytes(t, 8, 8, "png")`（`render_art_lyrics_test.go` 已定义）。

## Goals / Non-Goals

- Goals：覆盖有封面/坏封面/懒加载/尺寸变化四条路径及同步高亮的浏览回弹逻辑。
- Non-Goals：不测试完整终端渲染帧（已有 golden）；不请求在线歌词。

## Decisions

- `CoverArt` 直接赋 PNG 字节；`CoverPath` 用 `os.WriteFile` 写 PNG 到 `t.TempDir()`。
- `buildLyricsProvider` 依赖 `store.LyricsCacheDir()`（XDG_CACHE_HOME 或 HOME），用 `t.Setenv("XDG_CACHE_HOME", t.TempDir())` 隔离并断言返回 `*lyrics.ChainProvider` 且 `Providers[0]` 类型为 `lyrics.LocalLRCProvider`。
- `syncLyricsActive` 的 browse 回弹需要非 nil `player`；但 `getCoverArt` 与 `syncLyricsActive` 的 player 依赖无法在无设备测试中满足——因此 `syncLyricsActive` 仅验证已有 nil-safe 分支（本测试不覆盖有 player 的 browse 回弹）。

## Risks / Trade-offs

- 低风险：仅新增测试。
