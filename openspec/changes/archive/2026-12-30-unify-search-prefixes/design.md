# Design

## 匹配函数

- 新增包内辅助 `matchTrackQuery(t library.Track, raw string) bool`：调用既有 `parseSearchQuery(raw)` 与 `trackMatchesQuery`；空查询返回 true。曲库、队列、最近三处共用 `parseSearchQuery` / `trackMatchesQuery` 的语义，不再各自维护子串拼接。
- 队列：`queueMatches(id, raw)` 查找曲目后返回 `matchTrackQuery(*t, raw)`；`applyQueueFilter` 与 `refreshQueueFilter` 不再预先 `strings.ToLower(raw)`，直接把 `raw`（已 TrimSpace）传入。过滤 chip 与空态仍显示原始 `raw`。
- 最近：`recentMatches(idx, raw)` 返回 `matchTrackQuery(recentTracks[idx], raw)`；`applyRecentFilter` 与 `refreshRecentFilter` 同步传原始查询。
- 默认（无前缀）语义为标题、艺术家、专辑艺术家、专辑子串匹配（`trackMatchesQuery` 的 `searchFieldAny`），比旧的标题+艺术家略宽，与曲库一致。

## 兼容性

- 现有测试使用 `blue`（标题命中）与关键词命中艺术家/标题的场景在默认字段下仍然命中；专辑名新增命中需检查现有测试预期。
- 前缀如 `s:`、`a:`、`t:`、`f:`、`g:`、`y:` 在队列与最近浮层初次生效；`f:` 匹配曲目 `Format()`（扩展名大写），`g:` / `y:` 匹配标签。
