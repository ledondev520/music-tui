# Design

## 状态

- `QueueState.undoClear *undoQueueClear`，`undoQueueClear{ids []string, cursor int, expiresAt time.Time}`。
- 记录只在 `actionQueueClear` 真正清空非空队列时写入；空队列触发 `queue.clear` 不覆盖已有记录（通常也没有）。

## 动作与键位

- `actionQueueUndoClear ActionID = "queue.undo_clear"`，物理键 `u`，仅 `scopeOverlayQueue`，Group groupObject，LabelKey `hint_undo`（与歌单撤销一致），DescKey `action_queue_undo_clear`（"Undo queue clear" / "撤销清空队列"）。
- 不与队列浮层既有键（`/`、`x`、`C`、`J/K`、`g/G`、`Enter`、`Esc`）冲突；后续搜索输入等输入态不受影响。
- `handleQueueAction` 新增 `actionQueueUndoClear`：
  - 若 `undoClear == nil`：状态栏 `T("queue_undo_none")`（"Nothing to undo" / "没有可撤销的操作"），不改队列。
  - 若 `time.Now().After(expiresAt)` 或 `len(a.ids) != 0`：清除记录、状态栏 `T("undo_expired")`。
  - 否则恢复 `ids`（拷贝）、`cursor` 夹紧到 `len(ids)-1`，清除 `undoClear`，`refreshQueueFilter()`（清空后过滤已被清除）、状态栏 `T("queue_restored")`（"Restored %d queued tracks" / "已恢复 %d 首队列表曲目"）。`ovlScrollRow` 归零并 `keepQueueCursorVisible`。

## 生命周期

- `actionQueueClear` 保存 `append([]string(nil), a.ids...)` 与清空前的真实光标索引（过滤态下为 `queueIndexOf(a.cursor)`，无过滤时为 `a.cursor`，越界归 0）。
- 期间若有其他队列变化（重新入队、消费队首、移除、移动、播放选中），`len(a.ids) != 0` 或队首消费后可能仍为空：消费使队列变空且仍在 5 秒内时，按撤销语义恢复清空前的完整队列是合理的例外，但为避免与消费冲突，`popPlayableQueueID` 与 `actionQueuePlaySel` 也清除 `undoClear`。`actionQueueAppend`/`Insert` 不清除记录，但 `len(a.ids) != 0` 时撤销判定过期并清除。
- 浮层关闭/重新打开不清除记录（5 秒窗口按时间判断）；`queue.undo_clear` 仅队列浮层可用，且排队操作仍可通过 `globalAction` 的 `actionQueueOpen` 重新打开浮层后撤销。
- 不持久化，不写入 `saveSession`。

## 渲染

- 空队列 footer 现有逻辑：仅显示关闭 chip（`footerHints` 在 `len(a.ids)==0` 时仅保留 `actionQueueClose`），保持规格「空队列仅关闭」不变。清空后状态栏瞬态消息提示 `Undo`? 消息文案包含 `u` 提示不必要——状态栏 footer 规则不变，发现性由清空后的状态提示给出：在保存撤销记录时把 `queue_undo_hint` 附加到清空提示？`queue.clear` 目前无状态提示。改为：清空后显示 `T("queue_cleared")`（"Queue cleared — press u to undo" / "队列已清空 — 按 u 撤销"），2 秒过期。仅作为状态栏消息，不改变 footer。
