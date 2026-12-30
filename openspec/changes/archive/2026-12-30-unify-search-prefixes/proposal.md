# Proposal: unify-search-prefixes

## Why

搜索前缀（`s:` 艺术家、`a:` 专辑、`t:` 标题、`f:` 格式、`g:` 流派、`y:` 年份）目前只在本地曲库、添加到歌单面板与歌单曲目层生效；队列浮层与最近播放浮层的搜索仍是简单的标题+艺术家子串匹配，同一个查询在队列/最近浮层与曲库中得到不同结果，界面提示里却列出了相同的前缀语法（例如在队列浮层搜索框中看到的占位提示也列出了前缀）。将两个浮层的搜索统一到同一套 `parseSearchQuery` / `trackMatchesQuery` 语义，行为一致、可预测。

## What Changes

- 队列浮层过滤：`queueMatches` 改为使用 `parseSearchQuery(raw)` + `trackMatchesQuery`；`applyQueueFilter` / `refreshQueueFilter` 保存原始查询并每次按解析后的字段与关键词匹配。队列项的艺术家匹配沿用曲库语义（Artist 与 AlbumArtist）；缺失曲目不匹配任何非空查询。过滤 chip 与空态仍显示原始查询词。
- 最近播放浮层过滤：`recentMatches` 同样改用统一解析与匹配；其余行为（光标保持、Esc 清除、空态、过滤 chip、重放后保留过滤）不变。
- 过滤 chip 显示原始输入（例如 `g:jazz`），与曲库过滤 chip 一致。
- 文档：帮助与搜索占位文案已声明前缀语法，无需改文案；README 搜索过滤行补充说明队列与最近浮层同样支持前缀。
- 规格：`playback-queue` 修改「队列浮层搜索」；`playback-history` 修改「最近播放浮层搜索」；`library-browsing` 修改「搜索语义统一」补充浮层同语义场景。

### Non-Goals

- 不改变曲库搜索语义，不新增前缀。
- 不改变过滤快捷键、空态文案或光标行为。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-queue`: 队列浮层搜索前缀语义。
- `playback-history`: 最近播放浮层搜索前缀语义。
- `library-browsing`: 搜索语义统一覆盖队列与最近播放浮层。

## Impact

- `internal/tui/queue.go`: `queueMatches` 签名改为接收 `searchField, q` 或 raw；`applyQueueFilter` / `refreshQueueFilter` 解析一次并传给匹配函数。
- `internal/tui/recent.go`: `recentMatches` 与 `applyRecentFilter` / `refreshRecentFilter` 同步。
- 测试：`internal/tui/queue_search_test.go`、`recent_search_test.go` 增加前缀用例；CHANGELOG。
- 现有以查询 `"blue"` 等纯文本运行的测试依赖「标题+艺术家」默认匹配；统一匹配的默认字段为标题+艺术家+专辑艺术家+专辑，可能让额外条目匹配（需检查并调整预期，例如某队列测试中 `blue` 匹配专辑 Kind of Blue 的曲目也会命中——旧测试已预期两首，检查无新增命中）。
