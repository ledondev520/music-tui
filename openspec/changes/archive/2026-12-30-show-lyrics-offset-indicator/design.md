# Design

## 徽标格式

- `formatLyricsOffsetBadge(d time.Duration) string`：`d == 0` 返回 ""；否则 `fmt.Sprintf("%+.1fs", d.Seconds())`（例如 `+0.5s`、`-1.5s`），与既有 `lyrics_offset_status` 的数字风格一致，跨语言无需 i18n 键。
- `lyricsOffsetBadgeVisible()`：`a.offset != 0 && a.currentTrack != nil && a.synced && len(a.lines) > 0`。纯文本歌词忽略偏移（规格既有行为），因此不显示。

## 状态栏

- 在 chip 组（state / retro / chip / queue）之后、动态状态消息之前追加 `offsetChip`，样式与 queue chip 相同（`blue` on `surface0`，`+0.5s` 两侧各加一个空格）；直接路径与 `renderStatusBarQuantized` 同步计算 `offsetW` 并计入 `baseW`/`prefixW`，保证宽度预算与窄终端仍在 `a.W` 内。
- Ascii profile：直接写纯文本（沿用写 chip 的 `!tc` 分支），不发射 SGR。

## 全屏歌词标题

- `renderFullLyrics` 的标题行（含图标与 "Lyrics" 标题）在有徽标时右侧拼接 `gradientText`/普通文本？实现为在 `renderFullLyrics` 取标题行宽后拼接 `" " + badge` 并 `clipToWidth` 到面板内宽，避免窄宽溢出。先用 grep 确认标题行生成位置。

## 文档

- 规格写 `lyrics-playback`（新增「歌词偏移常驻徽标」需求）与 `playback-control`（修改「播放页展示」保留所有原场景，补充徽标场景）；CHANGELOG。
