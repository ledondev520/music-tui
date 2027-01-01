# Proposal: listening-stats-favorite-marks

## Why

队列、最近播放、最常播放与重复曲目浮层在收藏集合加载后都会在行首显示 2 列收藏心形标记，让用户一眼看到哪些曲目已收藏；收听统计浮层的 `Top tracks` 行是唯一没有该标记的曲目排行浮层，且该浮层已支持 `L` 切换收藏，缺少即时反馈。

## What Changes

- 收听统计浮层 `Top tracks` 区块在收藏集合已加载（`favoriteSetReady`）时，在每行序号前显示 2 列收藏标记列（已收藏为实心心形图标加空格，未收藏留空）；该列计入行宽与右对齐播放次数计算，窄宽度下沿用 `renderListeningStatsTopRow` 的裁剪逻辑不换行、不超宽。
- 在浮层内触发 `library.like` 收藏/取消收藏成功后立即更新对应行标记（复用 `setFavoriteMembership`），无需重新打开浮层；收藏集合尚未加载时输出与既有渲染一致。
- 艺术家 / 专辑 / 曲风区块行无曲目 ID，不显示该列。

## Capabilities

- `library-browsing`：修改「浮层曲目收藏标记」需求，把收听统计浮层最常播放曲目行纳入。

## Non-Goals

- 不为艺术家/专辑/曲风行添加收藏列。
- 不改动其他浮层的标记逻辑。

## Impact

- `internal/tui/render_listening_stats.go`、`internal/tui/listening_stats.go`（如需要）、测试、README、CHANGELOG；规格 `library-browsing`。
