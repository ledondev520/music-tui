# Proposal: show-lyrics-offset-indicator

## Why

`[`/`]` 调整歌词偏移后只在状态栏闪现 2 秒提示，之后界面上没有任何常驻标记；用户看到歌词整体偏早/偏晚时无法判断是歌词本身的问题还是自己之前设过的偏移，也容易在调整后忘记已偏离 0。成熟播放器（foobar2000、MusicBee、Plexamp）在歌词面板标题处常显偏移值。为歌词面板加常驻偏移徽标，并在调整时保持既有瞬态提示。

## What Changes

- 状态栏偏移徽标：当当前曲目的歌词偏移不为 0 且存在同步歌词（或偏移已加载）时，状态栏在既有 chip 组中追加本地化偏移徽标（如 `+1.5s` / `-0.5s`），无色 Ascii 与彩色 profile 输出一致；偏移为 0 或无同步歌词时不显示。
- 全屏歌词面板标题行右侧追加同样的偏移徽标（全屏标题空间足够时），窄终端自动省略。
- 偏移徽标由 `formatLyricsOffsetBadge(offset)` 生成，`i18n` 不新增文案（数字+单位符号），保持中英文一致。
- 规格：`lyrics-playback` 新增「偏移徽标」需求；`playback-control` 修改「播放页展示」补充状态栏徽标与全屏标题徽标。

### Non-Goals

- 不改变偏移步长、范围、持久化或快捷键。
- 不在迷你播放器/右侧歌词面板标题加徽标（空间优先留给曲名与歌词）。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `lyrics-playback`: 偏移常驻徽标。
- `playback-control`: 播放页展示偏移徽标。

## Impact

- `internal/tui/lyrics_offset.go`: `formatLyricsOffsetBadge`、`lyricsOffsetBadgeVisible`。
- `internal/tui/render_statusbar.go`: 直接路径与 quantized 路径追加徽标与宽度计算；`internal/tui/render_player_full.go` / `render_lyrics.go`: 全屏歌词标题行追加徽标。
- 测试：`internal/tui/lyrics_offset_badge_test.go`（0 偏移不显示、正负显示、状态栏宽度不溢出、quantized 一致、全屏标题、Ascii 无色）；golden 无偏移输入不变；CHANGELOG。
