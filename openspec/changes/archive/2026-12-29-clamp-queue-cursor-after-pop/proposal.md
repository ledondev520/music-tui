## Why

`popPlayableQueueID` 在弹出队首可播放曲目并提前返回时只缩短了 `a.ids`，没有夹紧队列浮层光标 `cursor`。当队列浮层打开且光标位于末项时触发酵发切歌（自然播完或 `playback.next` 走队列），弹出的队首使队列变短，光标越界，浮层不再高亮任何一行；直到关闭并重新打开浮层才被夹紧。

## What Changes

- `popPlayableQueueID` 在每次弹出后（包括找到可播放曲目提前返回的路径）夹紧 `cursor` 到新的队列范围。
- 更新 playback-queue 规格：队列消费导致队列缩短时光标始终有效。
- 新增测试：光标位于队尾时消费队首曲目，光标夹紧到新的末项。

## Capabilities

`playback-queue`：补充队列面板光标在消费后的有效性要求。

## Impact

- 代码：`internal/tui/queue.go`、`internal/tui/phase3_test.go`（或 handlers_more_test.go）
- 不影响队列消费顺序、入队与生命周期。
