## Why

上一轮把曲目列表、添加曲目面板与分组列表的右侧列宽改为按内容宽度展开（下限 10 列）时，只保证中间列至少 4 列，但没有在面板过窄时继续收缩右侧列，也没有截断右侧文本。实测窄面板（内宽 8～16 列）下：曲目列表的 `FLAC 100:05` 与添加曲目面板的 `00:05` 被折成两行，分组列表的 `100000 tracks` 被折成 `100000` + `tracks` 两行，歌单列表的 `100000 tracks` 同样折行；这些都会打乱面板行数、错位并溢出内宽。成熟 TUI 在窄宽度下会截断固定列而不是换行。

## What Changes

- 曲目列表共享引擎、添加曲目面板与分组列表：当中间列已为最小 4 列而右侧列仍使总宽超出时，右侧列收缩到剩余宽度（可为 0），右侧文本按列宽截断（超过时以 `…` 结尾）。
- 歌单列表：右侧计数列按缓存宽度（至少 4 列）在窄面板下收缩，右侧计数文本按列宽截断；`tickMarquees` 的跑马灯宽度使用同一收缩规则。
- 正常宽度（中间列 ≥ 4 且右侧列宽足够）下输出与宽度完全不变；golden 快照无变化。

## Capabilities

- `library-browsing`：修改「曲目列表右侧格式时长列按内容宽度排版」与「分组视图右侧计数列按内容宽度排版」，各新增窄面板场景。
- `playlist-management`：修改「歌单列表跑马灯宽度与计数列一致」，新增窄面板场景。

## Non-Goals

- 不改变右侧列的最小宽度（10 列 / 4 列）规则，不改变正常宽度下的排版。
- 不调整表头或提示行的截断方式（已有最终宽度保护）。

## Impact

- 代码：`internal/tui/render_tracklist_shared.go`、`internal/tui/render_tab_playlist.go`、`internal/tui/render_tab_groups.go`、`internal/tui/render_cache.go`、`internal/tui/filter_index.go`、`internal/tui/width_test.go`
