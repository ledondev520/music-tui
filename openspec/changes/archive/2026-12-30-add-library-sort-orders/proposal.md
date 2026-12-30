# Proposal: add-library-sort-orders

## Why

本地曲库目前只有固定的「专辑艺术家 → 年份 → 专辑 → 曲目编号」一种顺序，用户无法按标题、年份、时长或格式浏览曲库。成熟终端与桌面播放器（cmus、ncmpcpp、foobar2000、MusicBee）都提供可循环切换的排序方式并记住选择。为本地曲库增加 `o` 键循环排序，满足按不同维度快速浏览的需要。

## What Changes

- 新增 `library` 包排序枚举 `SortOrder` 与对应比较器：默认「艺术家 / 专辑」（现有行为）、标题、专辑、年份（新→旧，缺失年份在后）、时长（短→长）、格式（音质高→低，同档按默认顺序）。所有排序对相同键使用现有默认顺序作为稳定兜底，结果确定。
- 本地曲库（Tracks / Albums / Artists 层级）按 `o`（`library.cycle_sort`）循环切换排序方式；切换后本地过滤列表、分组缓存与选中行滚动文本同步更新，光标跟随切换前选中的曲目，状态栏显示 2 秒本地化排序名称提示。
- 排序方式持久化到设置表（`sort_order` 键），启动与重扫后按保存值排序；缺失或非法值回退到默认顺序。
- 键位注册表在本地曲库作用域（`library.tracks`、`library.groups`、`library.group`）绑定 `library.cycle_sort` → `o`；帮助浮层、README 键位表自动更新。

### Non-Goals

- 不改变歌单内曲目顺序（歌单顺序由用户手动调整）、不改变队列顺序。
- 不提供升降序切换或单键反向排序；不提供按格式偏好过滤（已有独立设置）。
- 不修改版本号，不改变数据库 schema。

## Capabilities

### Modified Capabilities

- `library-browsing`: 新增本地曲库排序切换需求。
- `keybinding-system`: 新增排序切换键位绑定需求。

## Impact

- `internal/library/sort.go`: 新增 `SortOrder` 枚举、`SortTracks(tracks, order)` 与各比较器。
- `internal/store/settings_keys.go`: 新增 `KeySortOrder` 常量。
- `internal/tui/state.go` / `new_app.go`: `LibraryState.sortOrder`，偏好恢复与启动排序。
- `internal/tui/keys_tracklist_shared.go` / `actions_filter.go` / `update.go`: `cycleSortOrder`、重扫后排序、分组缓存失效。
- `internal/tui/keymap.go` / `keymap_display.go`: `library.cycle_sort` 动作与绑定。
- `internal/tui/i18n.go`: 排序名称与提示文案（中英）。
- `README.md`（功能表与生成键位表）、`help.golden` 与彩色 profile help 快照、`CHANGELOG.md`。
