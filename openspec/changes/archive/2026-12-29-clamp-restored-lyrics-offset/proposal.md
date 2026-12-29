## Why

歌词偏移调整时限制在 ±30 秒（`maxLyricsOffset`），但 `loadLyricsOffset` 从 `settings` 表恢复持久化值时不做夹紧：若保存的值被外部修改、旧版本写入或数据库异常导致超过 ±30 秒，恢复后的偏移会超出正常范围，且用户再触发一次偏移动作时 `adjustLyricsOffset` 会直接把值夹到边界，造成跳变。同时超大毫秒值转成 `time.Duration` 可能溢出。

## What Changes

- `loadLyricsOffset` 解析持久化毫秒值后夹紧到 `[-maxLyricsOffset, +maxLyricsOffset]`，非法值仍返回 0。
- 新增测试：持久化值超出 ±30 秒时恢复为 ±30 秒；非法与空值仍为 0；边界值保持。
- 更新 `lyrics-playback` 规格，补充恢复偏移的边界夹紧场景。

## Capabilities

- `lyrics-playback`：恢复的按曲目歌词偏移被限制在 ±30 秒内。

## Impact

- 文件：`internal/tui/lyrics_offset.go`、`internal/tui/phase5_test.go`（或新测试）。
- 不受影响：正常范围偏移的持久化/恢复、纯文本歌词忽略偏移、偏移按键行为。
