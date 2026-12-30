# Proposal: recent-top-played-sort

## Why

最近播放浮层固定按最新播放在前；最常播放浮层固定按次数降序。用户有时想找「最近常听的艺人/专辑」或「最近听过的同格式曲目」，但只能搜索不能排序。列表类界面（本地曲库、歌单曲目、队列浮层）都已支持按字段排序循环（`o`），最近播放与最常播放浮层作为同级的模态列表浮层缺少一致的排序能力。

## What Changes

- 最近播放浮层作用域（`overlay.recent`）新增 `replay.sort` 绑定 `o`：在「最近播放（默认，最新在前）、标题、艺术家、专辑、格式、年份、时长」之间循环切换，按所选字段对历史条目排序（字段相同保持最近播放顺序）；排序独立于本地曲库排序，不持久化；状态栏显示本地化排序名称（复用 `sort_status`）；过滤生效时保持过滤并重算显示行、光标回到原选中曲目；空历史无操作。
- 最常播放浮层作用域（`overlay.top_played`）新增 `top_played.sort` 绑定 `o`：在「播放次数（默认，次数降序）、标题、艺术家、专辑、格式、年份、时长」之间循环；排序不修改统计，不影响默认打开顺序（重载后恢复默认）；过滤时同样重算并保持光标曲目。
- 规格：`playback-history` 新增「最近播放与最常播放排序」需求；`keybinding-system` 新增浮层排序键位需求。

## Capabilities

- `playback-history`
- `keybinding-system`

## Impact

- `internal/tui/keymap.go`（ActionID、`o` 绑定、i18n 描述）、`recent.go`、`top_played.go`、`state.go`（排序状态字段）、`i18n.go`（排序名称复用 `sort_*` 与「播放次数」「最近播放」标签新增键）；帮助 golden 与 README 键位表刷新；新增 `recent_top_played_sort_test.go`。
