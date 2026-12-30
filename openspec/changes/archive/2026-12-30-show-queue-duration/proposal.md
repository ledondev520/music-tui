# Proposal: show-queue-duration

## Why

队列浮层目前只显示序号与「标题 · 艺术家」，看不到每首曲目的时长，也看不到队列总时长。成熟播放器（cmus 的队列视图、foobar2000、MusicBee、Strawberry）都会在队列/待播列表右侧展示曲目时长，并在头部或底部给出剩余/总时长，方便用户判断队列还能播放多久。本轮为队列浮层增加右侧时长列与头部总时长。

## What Changes

- 队列浮层每行右侧新增右对齐时长列（`mm:ss`，超过 1 小时为 `h:mm:ss`）；缺失曲目与时长未知（0）的行不显示时长但保持列对齐；宽度不足以同时容纳序号、标题与时长列时按既有规则丢弃时长列（与最近播放/最常播放浮层的列丢弃策略一致），不截断标题。
- 队列浮层标题行在宽度允许时右侧显示队列总时长（仅在库中存在的曲目计入，缺失曲目跳过），本地化模板 `queue_total_duration`（EN `Total %s` / ZH `共 %s`），并在过滤态同时保留过滤 chip。
- 规格：`playback-queue` 修改「队列面板」说明时长列与总时长。
- README 队列行补充说明；CHANGELOG。

### Non-Goals

- 不改变队列顺序、持久化或操作语义。
- 不改变最近播放、最常播放浮层的列。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-queue`: 队列面板时长展示。

## Impact

- `internal/tui/render_overlays.go`: `renderQueueOverlay` 增加时长列与标题总时长。
- 测试：`internal/tui/queue_duration_test.go`；刷新 golden；README、CHANGELOG。
