## Why

曲目列表头部渲染对当前播放曲目连续调用两次 `ctx.PlayingPos(a.currentTrack.ID)`（一次判断是否在列表中，一次取位置 +1）。歌单曲目层级的 `PlayingPos` 是线性扫描 `plTracks` 的字符串比较，长歌单每帧因此多扫一遍整表。

## What Changes

- 头部渲染只调用一次 `ctx.PlayingPos`，复用结果计算 `x/total` 文本。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render_tracklist_shared.go`
- 不受影响：头部文本与渲染输出
