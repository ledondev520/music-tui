# Proposal: add-queue-clear-undo

## Why

播放队列浮层支持清空（`queue.clear`），但误按 `C` 会立刻丢失全部待播曲目，没有任何挽回手段；歌单移除已有 5 秒撤销窗口（`playlist.undo`），队列却缺少对等保护。成熟播放器（MusicBee、foobar2000）对清空队列会提供确认或撤销。为队列清空加入与歌单移除一致的 5 秒撤销：清空后状态栏提示并可立即恢复。

## What Changes

- 新增动作 `queue.undo_clear`（`C` 在清空后 5 秒窗口内再次触发即恢复；全局作用？不——仅队列浮层作用域绑定，与 `queue.clear` 同键不冲突会导致注册表重复键错误，故改用 `u` 键，与歌单撤销一致）。
- 队列清空时记录 `QueueState.undoClear *undoQueueClear{ids []string, cursor int, expiresAt time.Time}`；清空同时清除过滤与输入（既有行为），但先把清空前的真实队列 `ids` 与光标存入撤销记录。
- 队列浮层触发 `queue.undo_clear`：若记录存在、未过期（5 秒内）且当前队列为空，则恢复完整队首顺序 `ids` 与光标（夹紧），并显示本地化恢复提示；超过 5 秒或队列非空（例如期间已重新入队/消费/播放）时清除撤销记录并提示撤销已过期。
- 重新打开队列浮层后撤销仍可用（记录保存在 App 上，不随浮层关闭清除）；`queue.undo_clear` 在队列非空或没有撤销记录时显示过期/无记录提示，不改变队列。
- 帮助浮层与 README 键位表由注册表生成。
- 规格：`playback-queue` 修改「队列面板」需求（保留原有全部场景并补充清空撤销场景）；`keybinding-system` 新增「队列清空撤销键位」需求。

### Non-Goals

- 不改变 `queue.clear` 的即时清空语义（不弹确认框）。
- 不持久化撤销记录到会话；重启后不恢复。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-queue`: 队列清空撤销。
- `keybinding-system`: 队列浮层 `u` 绑定。

## Impact

- `internal/tui/state.go`（`QueueState.undoClear`）、`internal/tui/queue.go`（`actionQueueClear` 记录、`actionQueueUndoClear`、过期清理）、`internal/tui/keymap.go`、`internal/tui/i18n.go`、`README.md`、golden、`CHANGELOG.md`。
- 测试：`internal/tui/queue_undo_test.go`。
