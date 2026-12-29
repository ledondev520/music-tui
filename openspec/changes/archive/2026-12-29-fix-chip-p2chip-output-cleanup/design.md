## Context

`App` 已持有 `scanCancel` 与 `netCancel` 两个取消函数，但没有覆盖 8-bit 转换。转换通常在数秒到数十秒内完成，但卡住时会持续到 10 分钟超时；退出时 `Cleanup` 只取消扫描并删除 `tmpDir`。

## Goals / Non-Goals

- Goals：应用退出时取消在途 `p2chip` 进程并清理残缺输出文件。
- Non-Goals：不改变转换超时时长；不引入进程组管理（`Cmd.Run` 只启动单个 p2chip 进程）。

## Decisions

- `App` 增加 `chipCancel context.CancelFunc`（或在 `ChipState` 中新增 `chipCtx context.Context` + cancel）。`cmdToggleChip` 启动转换前 `context.WithTimeout(a.chipCtx, chip8Timeout)`；`Cleanup` 调用 `chipCancel`（非 nil 时）。为兼容手工构造的 `&App{}`，使用 `if a.chipCtx != nil` 选择父上下文，nil 时回退 `context.Background()`。
- 失败分支在 goroutine 内 `os.Remove(outPath)`（仅删除本次生成路径），`chip8DoneMsg{err: ...}` 保持不变。
- 备选：仅在 `Cleanup` 中等待 goroutine 结束——需要新增 WaitGroup，且仍无法中断长阻塞进程，否决。

## Risks / Trade-offs

- 失败时 `outPath` 可能是预先存在且被其他转换复用的文件——但 `chip8CacheKey` 已含参数且 `chipOrigin` 清空后同曲目才重新转换，删除失败产物是安全的；若并发同路径转换，`chipBusy` 已串行化。
