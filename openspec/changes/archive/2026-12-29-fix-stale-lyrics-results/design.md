## Context

`playResultMsg` 在重置歌词状态后立即调用 `cmdLoadLyrics`，后者取消上一次请求并在后台 fetch。原逻辑只用 `trackID` 做旧应答判断，无法区分同一曲目上的两次请求，也无法阻止旧请求的取消错误重置 loading。

## Decisions

- 复用 chip 修复中的世代号模式：`lyricsGen uint64` 在 `clearLyricsState()` 中递增（切歌、停止、曲目移除、播放结束都会调用它）。
- `clearLyricsState()` 同时调用并清空 `netCancel`，确保停止播放后不再有网络请求在途。
- `lyricsLoadedMsg` 增加 `gen`，`Update` 首先比较世代，不匹配直接返回；匹配时只处理 `trackID == currentTrack.ID` 的载荷并设置 `lyricsLoading = false`。
- 备选：仅比较 `trackID` 并仅在 match 时改 loading——无法覆盖同一曲目重放时旧应答晚到的竞态；否决。

## Risks / Trade-offs

- 手写测试消息零值 `gen` 与初始 `lyricsGen=0` 兼容，现有测试无需修改。
