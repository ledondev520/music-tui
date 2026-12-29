## Context

`render_cache.go` 对无封面的曲目缓存 `buildCoverPlaceholderSized` 的渲染结果；切换图标集不会清空该缓存，直到切歌或尺寸变化才重渲染。为了让图标集立即生效，切换图标集时需清空封面缓存（`coverRendered`）——与 `syncMarquees` 清空封面缓存的做法一致。

## Decisions

- 新增 `iconCoverPlaceholder()`：Nerd Font `\U000f0384`，Emoji `♪`，Plain `#`。
- `buildCoverPlaceholderSized` 使用该函数。
- `settingsActivateField` 的 `settingsFieldIconSet` 分支在切换后清空 `a.coverRendered`，确保占位框（及任何图标相关缓存）下一帧重渲染。
- 不修改封面缓存判定键，避免影响现有缓存测试。

## Risks / Trade-offs

- 每次切换图标集多一次占位框重渲染（小字符串，可忽略）。
