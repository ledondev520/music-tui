# Proposal: add-recent-remove-entry

## Why

最近播放浮层只能整表清空（`C`），无法移除某一条不想再看到的记录；误播一首歌后只能清空全部历史或忍受它留在列表里。成熟播放器（MusicBee、foobar2000）的最近列表支持逐条删除。本轮为最近播放浮层增加 `x`（`replay.remove`）逐条移除：删除该曲目的历史记录但不影响其累计播放统计，浮层保持打开、光标夹紧、过滤结果重算。

## What Changes

- 存储：`Store.RemovePlayHistory(trackID string) error` 删除 `play_history` 中该曲目的行；`track_stats` 保持不变；空 ID 无操作。
- TUI：新动作 `actionReplayRemove ActionID = "replay.remove"`，物理键 `x`（与 `scopeOverlayQueue` 的 `queue.remove` 一致），仅绑定 `scopeOverlayRecent`；`handleRecentAction` 新增分支：取显示光标对应的真实历史曲目，从 `recentTracks` 与 `recentTimes` 同步删除该下标，`refreshRecentFilter()`、`clampRecentCursor()`、`keepRecentCursorVisible()`，状态栏显示本地化提示（`Removed %s` / `已移除 %s`），并返回 `cmdRemovePlayHistory(id)` 持久化删除；空历史或无有效光标时无操作。
- footer 槽位：最近播放浮层非空 footer 从 5 个 chip（播放、入队、收藏、清空、关闭）扩展为包含移除——调整为 `{replay.play_selected, queue.append, replay.remove, replay.clear, replay.close}`（收藏 `L` 仍可用但不再占 footer 槽位，保持 5 槽上限；README 键位表仍列出 `L`）。空历史 footer 仍仅关闭。
- 帮助/README 键位表由注册表重新生成。
- 规格：`playback-history` 新增「逐条移除最近播放」需求；`keybinding-system` 新增「最近播放移除键位」需求。

### Non-Goals

- 不提供移除撤销；不移除累计播放统计（`track_stats` 独立）；不影响当前播放与队列。
- 不修改 `replay.clear` 清空全部行为。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-history`: 逐条移除最近播放记录。
- `keybinding-system`: 最近播放浮层 `x` 绑定与 footer 槽位。

## Impact

- `internal/store/history.go`: `RemovePlayHistory`；`internal/store/history_test.go` 用例。
- `internal/tui/recent.go`: `actionReplayRemove` 处理与 `cmdRemovePlayHistory`；`internal/tui/keymap.go` / `keymap_display.go` / `i18n.go`。
- 测试：`internal/tui/recent_remove_test.go`；README、golden、`CHANGELOG.md`。
