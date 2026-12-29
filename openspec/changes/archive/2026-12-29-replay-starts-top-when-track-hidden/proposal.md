## Why

播放控制动作在曲目列表中被触发时，当前播放曲目若被搜索过滤或格式偏好隐藏，列表光标（`cursorPos`）指向的并非当前曲目。此时按 `playback.play` 的行为与既有“当前曲目不在过滤列表时下一首从列表首项继续”的约定不一致：它会判断光标曲目是否等于当前曲目并可能误进入全屏，而不是播放光标选中的曲目。

## What Changes

- `playback.play` 对“再次按播放进入全屏”的判断保持不变：仍仅当光标所选曲目就是当前播放曲目时进入全屏；光标曲目与当前曲目不同时始终播放光标曲目。

## Capabilities

- `playback-control`（修改）

## Impact

- 仅涉及 `internal/tui` 曲目列表共享播放动作与 `playback-control` 规格。

## Non-Goals

- 不改变 `playback.next` 在隐藏当前曲目时的行为（已由现有场景覆盖）。
- 不改变全屏切换绑定。
