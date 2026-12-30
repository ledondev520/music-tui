# Proposal: add-genre-year-search-prefixes

## Why

搜索前缀目前只有 `s:` 艺术家、`a:` 专辑、`t:` 标题、`f:` 格式。曲库已持久化 `genre` 与 `year` 标签（`tracks.genre`、`tracks.year`），排序与信息浮层都使用它们，但用户无法按流派或年份筛选，只能靠默认全文匹配偶然命中艺术家/专辑/标题。成熟播放器（Foobar2000、MusicBee、Spotify 的 genre/year 过滤）都支持按流派和年份检索；补全前缀语法是对现有共享搜索器的自然扩展，无需新界面。

## What Changes

- 共享搜索解析新增两个前缀：`g:`（流派 genre，匹配 `Track.Genre`）与 `y:`（年份 year，匹配 `Track.Year`，支持 `"1959"`、`"1959-01-15"` 这类前缀包含匹配）。
- 前缀语义在本地曲库、分组下钻、添加曲目面板、歌单曲目搜索（均由 `parseSearchQuery` / `trackMatchesQuery*` 驱动）同时生效；未知前缀仍按普通全文处理。
- `f:`（格式）保持现状。搜索占位符与 README 功能表/快捷键说明更新为 `s: 艺术家 a: 专辑 t: 标题 f: 格式 g: 流派 y: 年份`；规格 `library-browsing` 的「搜索语义统一」更新。
- 空查询与仅前缀（如 `g:`）行为：`g:` 后为空时按原语义匹配全部（与现有 `s:` 一致）。

### Non-Goals

- 不做组合前缀（`g:jazz y:1959` 同时限定的语法）；保持单前缀模型。
- 不改变分组视图、排序、数据库 schema。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `library-browsing`: 搜索语义统一 增加 `g:` / `y:` 前缀及场景。

## Impact

- `internal/tui/search.go`: `searchField` 新值 `searchFieldGenre` / `searchFieldYear`，`parseSearchQuery` 与 `trackMatchesQueryPre` 分支。
- `internal/tui/search_test.go`: 扩展等价性用例与新增前缀测试。
- `internal/tui/i18n.go`: `search_placeholder` 文案补全前缀（中/英）。
- `README.md`: 功能表与生成的快捷键行（`keymap.go` 中 `actionSearch` 的 desc 若含前缀则同步）。
- `openspec/specs/library-browsing/spec.md`、`CHANGELOG.md`。
