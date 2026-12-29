## Why

`cmdToggleChip` 的转换命令把 `outPath` 作为位置参数传给 `p2chip`，但 `p2chip` 转换失败或超时被终止时可能留下半写入的 `outPath`；更关键的是：

- `chip8DoneMsg` 返回后 `chipPath` 被缓存，但如果用户在转换过程中退出应用（`Cleanup` 只删除 `tmpDir`，正常）、或转换失败后临时目录里留下残缺文件，下一次同参数识别——`chipOrigin/chipPath` 只在成功消息后才赋值，失败不影响缓存命中判断，逻辑上无问题；
- 真正缺口：`Cleanup` 删除 `tmpDir` 时若后台转换 goroutine 仍在写文件（`os.RemoveAll` 与 p2chip 进程写并发），进程退出后可能留下重新创建的临时目录或残缺产物，且 `cmdToggleChip` 的转换 `exec.CommandContext` 只绑定独立的 `context.WithTimeout`，而非 App 生命周期——退出时不会取消后台转换，进程要等到 `p2chip` 超时（10 分钟）才结束。

## What Changes

- 为 `App` 增加可取消的应用级上下文（`appCtx`/`appCancel`，在 `Cleanup` 中取消）；`cmdToggleChip` 的转换命令从 `appCtx` 派生超时上下文，退出时立即终止 `p2chip` 子进程。
- 转换失败或上下文取消时删除可能残留的半成品输出文件。
- 新增测试：`Cleanup` 后转换上下文已取消；失败分支输出文件被清理（用临时替代命令/不存在的命令验证）。
- 更新 `audio-effects` 规格「8-bit 转换失败处理」。

## Capabilities

- `audio-effects`：退出时终止在途 8-bit 转换并清理残缺输出。

## Impact

- 文件：`internal/tui/app.go`、`internal/tui/new_app.go`（如需要）、`internal/tui/actions_chip.go`、相关测试、`openspec/specs/audio-effects/spec.md`（通过 delta）。
- 不受影响：正常转换/缓存/交叉淡入淡出流程、p2chip 参数拼接。
