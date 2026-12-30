# Proposal: multi-token-search

## Why

当前搜索只解析一个词项：带空格的输入要么整体当作一个子串（如 `blue green` 只在某字段恰好连续包含 `blue green` 时命中），要么在带前缀后把剩余全部内容当作该字段的关键词（`g:rock y:1970` 实际搜索流派是否包含 `rock y:1970`）。成熟应用（fzf、Apple Music、MusicBee、Spotify 桌面端）的搜索都把空格分隔的多个词按 AND 组合，并允许引号保留短语。统一搜索语义覆盖的所有界面（本地曲库、添加曲目面板、歌单曲目层、播放队列浮层、最近播放浮层、最常播放浮层）目前都共用同一套单关键词解析，适合一次性升级为多词项匹配。

## What Changes

- 搜索解析：新增多词项解析——按空白切分查询为若干词项，每项独立支持 `s:`、`a:`、`t:`、`f:`、`g:`、`y:` 前缀；所有词项 SHALL 同时匹配（AND）；空词项忽略，全部为空视为无查询；双引号包裹的内容保留含空格短语并作为一个词项，引号本身不参与匹配（`a:"kind of blue"` 同时可用前缀与引号）。
- 所有曲目搜索入口（`matchTrackQuery`、`selectTrackIndices`、`selectDrilldownIndices`）改用多词项解析；队列、最近播放、最常播放浮层经 `matchTrackQuery` 自动获得相同语义。
- 歌单列表搜索同步支持空格分隔多词 AND 与引号短语（不涉及字段前缀，仍按歌单显示名称子串匹配）。
- 规格：`library-browsing` 修改「搜索语义统一」；`playlist-management` 修改「歌单列表搜索」。
- README 搜索行说明多词 AND 与引号短语；CHANGELOG。

### Non-Goals

- 不支持 OR、NOT、正则等布尔语法。
- 不新增字段前缀，不改变单关键词与空前缀（如 `g:`）行为。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `library-browsing`: 多词项 AND 与引号短语搜索语义。
- `playlist-management`: 歌单列表多词项过滤。

## Impact

- `internal/tui/search.go`: 词项解析（`tokenizeSearch`/`parseSearchTokens`）与多词匹配；`selectTrackIndices`/`selectDrilldownIndices`/`matchTrackQuery`。
- `internal/tui/playlist_list_search.go`: 歌单名称多词匹配辅助。
- 测试：`internal/tui/search_test.go`、`playlist_list_search_test.go` 等；README、CHANGELOG。
