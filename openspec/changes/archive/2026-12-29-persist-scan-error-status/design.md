## Context

`scanDoneMsg` 把手动或启动同步的 `msg.err` 存入 `a.scanErr`；`renderStatusBar` 在 `scanErr != nil` 时直接返回错误行，绕过播放状态 chip、队列计数和键位提示，且没有任何清除路径。已有 `statusMsg`/`statusMsgExpiry` 机制会在 tick 中于 `statusMsgDuration`（2 秒）后清空。

## Decisions

- 在 `scanDoneMsg` 中设置 `statusMsg = fmt.Sprintf(T("sync_error"), err.Error())` 与 2 秒过期，并清空 `scanErr`；因为 `statusMsg` 只在 tick 中过期，错误至少可见一个标准窗口，之后恢复正常状态栏。
- 移除 `renderStatusBar` 中 `scanErr` 的整行覆盖分支与 `App.scanErr` 字段；`loading` 扫描中状态保持不变。
