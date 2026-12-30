# Design

- `searchField` 枚举追加 `searchFieldGenre`、`searchFieldYear`（追加在末尾，避免影响既有值）。
- `parseSearchQuery` 识别 `g:` / `y:`（小写、TrimSpace 后判断）。`y:` 匹配 `Track.Year` 的子串（大小写不敏感；年份为数字，但沿用 `containsFoldPre` 保持统一语义，`1959-01-15` 可被 `y:1959` 命中）。
- `trackMatchesQueryPre` 新增两个分支，分别对 `t.Genre` 与 `t.Year` 调用 `containsFoldPre`。
- 默认全文匹配（无前缀）**保持不变**（标题/艺术家/专辑），不把 genre/year 混入默认匹配，以免改变既有搜索结果。
- 现有调用方 `selectTrackIndices`、`selectDrilldownIndices`、`selectPlaylistIndices`（歌单搜索复用 `selectTrackIndices`）无需修改。
- 文案：`search_placeholder` 中/英同步加入 `g:`、`y:` 前缀说明；`actionSearch` 的 DescKey 文案同样更新；README 由 `go generate ./...` 回填生成表（该生成只覆盖键位行，功能表中的搜索说明为手写，需同步编辑）。

## 规格与文档

- 修改 `library-browsing`「搜索语义统一」Requirement：前缀列表加入 `g:`、`y:`，并新增场景「流派前缀搜索」「年份前缀搜索」；MODIFIED block 复制原 Requirement 的全部原场景再追加。
- README 功能表搜索过滤行、快捷键 Normal/Groups/Playlist tracks 行中的前缀串改由 i18n 生成，因此改 i18n 后 `go generate` 自动回填。
