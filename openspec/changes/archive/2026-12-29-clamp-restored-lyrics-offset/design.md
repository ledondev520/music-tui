## Context

`loadLyricsOffset` 目前直接 `time.Duration(ms) * time.Millisecond` 返回，无范围检查。`adjustLyricsOffset` 在调整时已按 `maxLyricsOffset` 夹紧。

## Decisions

- 在 `loadLyricsOffset` 返回前将毫秒值夹紧到 `[-maxLyricsOffset.Milliseconds(), +maxLyricsOffset.Milliseconds()]`（先于 duration 转换，避免 int64 乘法溢出）。
- 不使用 `adjustLyricsOffset` 的"下次按键再夹紧"路径；恢复时即保持不变量。

## Risks / Trade-offs

- 无；上限内行为完全不变。
