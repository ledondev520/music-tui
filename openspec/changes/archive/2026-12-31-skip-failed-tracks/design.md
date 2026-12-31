# Design

- `playResultMsg` 增加 `trackID string`（失败时标识尝试的曲目）与 `auto bool`（该次播放来自自动前进/`playback.next`）。`cmdPlayTrackValue` 保持手动（auto=false）；新增 `cmdPlayTrackValueAuto(track)`/`cmdPlayTrackByIDAuto(id)` 供 `cmdAdvance` 使用（队列命中与 `cmdPlayNext` 都走 auto）。`cmdPlayPrev` 保持手动（用户显式选择上一首）。
- `App` 增加 `playFailTried map[string]bool`（连续失败链中已尝试曲目 ID）。成功播放（`playResultMsg` 无错误）清空该集合。
- `Update` 的 `playResultMsg` 错误分支：若 `msg.auto && msg.trackID != ""` 且加入 `playFailTried` 后仍有候选，则返回 `a.cmdSkipAfterFailure(msg.trackID)`，不显示错误（等待下一首结果）；否则（候选耗尽或手动）清空集合并按原样显示 `playback_error`。
- `cmdSkipAfterFailure(failedID)`：构造 `tea.Cmd`（同步函数，不阻塞）：先循环 `popPlayableQueueID()` 取队列首项，跳过 `playFailTried` 中的 ID（坏队列项被丢弃）；找到返回 `cmdPlayTrackByIDAuto`。队列耗尽后在当前过滤列表寻找失败曲目之后的候选：`start := filteredPos(failedID)`；顺序遍历 `filteredLen()` 位置（顺序模式不环绕到前面；循环/单曲/随机模式环绕），跳过已在 tried 中以及等于 failedID 的项；第一个候选返回 `cmdPlayTrackAuto(pos)`；没有则返回 nil（调用方显示错误）。
- 为保证候选耗尽时能显示最后错误并把清空逻辑留在一处：`cmdSkipAfterFailure` 返回 `(tea.Cmd, bool)`；bool=false 时 Update 走错误显示分支。
- i18n 复用 `playback_error`；无需新键。README 功能表在「多格式本地播放」补一句。

## Verification

- 新增 `internal/tui/skip_failed_tracks_test.go`：用 `&audio.Player{}`（PlaySource 失败）驱动 `playResultMsg{err, trackID, auto:true}` 验证：列表首曲失败自动尝试下一首；全部失败只显示一次错误且记录清空；单曲循环单曲失败不无限重试；队列首项失败自动跳过并继续队列；手动选曲失败不触发跳过；成功播放清空失败记录。
- 全套门禁。
