## Context

`CrossfadeToSource` 目前顺序：淡出（1.2s）→ stopCurrent → src.Open → seek → 新建流 → 淡入。`cmdToggleChip` 中的 Cmd 忽略 `CrossfadeTo` 错误并返回 `chipCrossfadeDoneMsg`。

## Decisions

- 将 `src.Open` 与 seek 准备移到淡出之前；失败立即返回，不改动 `p` 状态与 `vol`。淡出仍按原时长执行，然后 `stopCurrent` 安装新流。
- 在 `actions_chip.go` 中，切换/缓存命中 Cmd 检查错误；失败返回现有 `chip8DoneMsg{gen, err}`（`Update` 已在其错误分支释放 busy 并显示 `chip_convert_failed`）。
- 在 `update.go` `chip8DoneMsg` 成功分支的淡入淡出 Cmd 中检查 `CrossfadeTo` 错误：失败返回 `chipCrossfadeDoneMsg{gen, chipMode: msg.chipMode}`（保持原状态）并在消息中带错误字段，由 `Update` 显示错误并释放 busy；成功路径不变。
- `chipCrossfadeDoneMsg` 增加 `err error`；错误时显示 `chip_convert_failed`、若失败前已置 `chipPath/chipOrigin` 则保留缓存（下次仍可重试切换）。

## Risks / Trade-offs

- 淡出发生在打开成功之后，若打开耗时较长淡出开始稍晚；本地打开耗时极小。
