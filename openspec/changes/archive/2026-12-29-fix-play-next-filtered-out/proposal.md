## Why

`cmdPlayNext` 在当前播放曲目不在过滤列表（例如被搜索条件隐藏或格式偏好过滤）时把当前位置当作 0 再执行「下一首」逻辑：

- 顺序模式：`0 + 1 = 1`，跳过过滤列表首项；列表只有一项时直接发送 `playbackEndedMsg` 结束播放，而不是播放首项。
- 循环模式：`(0 + 1) % n`，同样从第二项开始，违背「从列表首项继续」。
- 随机模式：在洗牌序列中找不到当前曲目时把游标设为 0 后仍 +1，跳过 `shuffleIDs[0]`。
- 未播放任何曲目时按下一首也跳过首项。

## What Changes

- `cmdPlayNext` 区分「当前曲目在过滤列表中」与「不在（或未在播放）」：不在列表时顺序/循环/单曲模式播放过滤列表首项，不再误判为列表末尾；随机模式从未找到当前曲目时从洗牌序列首项开始而不额外跳过。
- 新增测试覆盖上述三种模式与单曲列表边界。
- 不改 `cmdPlayPrev`、队列消费顺序与 `playbackEndedMsg` 结构。

## Capabilities

- `playback-control`：明确「当前曲目不在过滤列表中时下一首从首项继续」在顺序/循环/单曲/随机模式下的行为。

## Impact

- 文件：`internal/tui/actions_playback.go`、`internal/tui/actions_unit_test.go`（或新增测试文件）、`openspec/specs/playback-control/spec.md`（通过 delta）。
- 不受影响：歌单播放、队列入队/消费、上一曲回绕逻辑。
