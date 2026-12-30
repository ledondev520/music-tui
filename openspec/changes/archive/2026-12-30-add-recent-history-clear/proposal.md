# Proposal: add-recent-history-clear

## Why

最近播放历史（`playback-history`）已经能记录和回看，但用户无法清空它：播放过敏感曲目或想重置记录时只能手动删除数据库文件。成熟播放器（Spotify、Apple Music、YouTube Music、cmus）都在历史/近期列表提供「清空历史」操作，通常带一步确认或一键清空，避免误触后无法恢复。

## What Changes

- 新增存储方法 `ClearHistory()`：清空 `play_history` 表全部记录（单条 `DELETE`）；曲库与歌单不受影响。
- 最近播放浮层新增清空动作：`replay.clear` 绑定到 `C`（与队列浮层 `queue.clear` → `C` 保持一致），在 `overlay.recent` 作用域执行时清空库内历史并清空内存 `recentTracks`、光标归零、滚动归零；非空历史时 footer 显示清空 chip，空历史时只保留关闭 chip（与队列浮层空态 footer 规则一致）。清空后浮层保持打开并显示空态文案。
- 清空操作显示 2 秒瞬态状态栏反馈（本地化文案 `history_cleared` / `玩播历史已清空`）。
- 规格：`playback-history` 增加「清空播放历史」要求；`keybinding-system` 键位表补充 `replay.clear` → `C`（`overlay.recent`）。

### Non-Goals

- 不做单条历史删除（选中项删除/撤销），保持与「清空」一致的最小心智模型；后续如有需要可另开变更。
- 不改动队列清空、歌单操作与持久化 schema。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-history`: 新增清空历史行为与浮层交互。
- `keybinding-system`: `replay.clear` 绑定与注册表说明。

## Impact

- `internal/store/history.go`: 新增 `ClearHistory` 及测试。
- `internal/tui/keymap.go`: 新动作 `replay.clear` → `C`（`scopeOverlayRecent`）。
- `internal/tui/keymap_display.go`: `footerSlots[scopeOverlayRecent]` 同步（空/非空动态）。
- `internal/tui/recent.go` / `render_overlays.go`: 清空处理与 footer 逻辑。
- `internal/tui/i18n.go`: 双语文案 `action_replay_clear`、`history_cleared`。
- `openspec/specs/playback-history/spec.md`、`openspec/specs/keybinding-system/spec.md`。
- `README.md` 由 `go generate ./...` 回填；`CHANGELOG.md` `[Unreleased] ### Added` 条目。
