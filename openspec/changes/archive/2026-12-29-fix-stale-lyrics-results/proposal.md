## Why

`cmdLoadLyrics` 每次发起请求都会取消上一次请求并启动新的后台请求，但 `lyricsLoadedMsg` 仅携带 `trackID`：

- 旧请求被取消后返回的错误消息（其 `trackID` 与当前曲目不同）会在 `Update` 中无条件执行 `a.lyricsLoading = false`，导致新曲目的歌词加载指示器提前消失；
- 当同一曲目被重新播放/重载（`trackID` 相同）时，旧请求迟到的取消错误会在新结果之后到达并把已加载歌词清空；
- 停止播放或曲目被移除时没有取消在途歌词请求。

## What Changes

- `LyricsState` 增加单调递增的 `lyricsGen`；`clearLyricsState()` 递增该世代并取消在途歌词请求（`netCancel` 非空时调用并清空）。
- `cmdLoadLyrics` 捕获发起时的 `lyricsGen` 写入 `lyricsLoadedMsg.gen`。
- `Update` 处理 `lyricsLoadedMsg` 时丢弃 `gen != a.lyricsGen` 的过期消息，不再触碰 `lines`/`lyricsLoading`；仅在当前世代的响应到达时结束 loading 状态。`trackID` 校验保留。
- 新增测试：旧世代结果（含同曲目重放场景）被忽略且不影响新请求的 loading 状态；`clearLyricsState` 取消在途请求。
- 更新 `lyrics-playback` 规格，补充过期歌词结果处理场景。

## Capabilities

- `lyrics-playback`：重新播放或切换曲目后，旧的在途歌词请求结果不得覆盖当前曲目歌词或提前结束加载状态。

## Impact

- 文件：`internal/tui/state.go`、`internal/tui/model.go`、`internal/tui/actions_settings.go`、`internal/tui/actions_playback.go`、`internal/tui/update.go`、`internal/tui/update_test.go`（或新测试）。
- 不受影响：provider 链、本地文件解析、缓存逻辑。
