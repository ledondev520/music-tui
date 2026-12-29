## Context

chip 操作的 Cmd 在后台 goroutine 中执行，结果通过消息回到 Update。`playResultMsg` 会无条件重置 `chipMode`/`chipBusy`/`chipConverting`，但没有机制区分消息属于哪一次曲目/转换。

## Decisions

- 使用 `chipGen uint64` 单调计数而不是比较 `currentTrack.ID`：切歌到同一曲目再切回、或同一曲目上连续两次转换也能正确区分；消息生成时捕获 `gen`。
- 在 `playResultMsg` 重置 chip 状态处 `a.chipGen++`；`cmdToggleChip` 构造的消息都带上当前 `chipGen`；`chip8DoneMsg` 处理里的淡入淡出 Cmd 也捕获当时的 `gen`。
- 世代不匹配时 `Update` 直接返回 `(a, nil)`，不改动 `chipBusy`/`chipPath`/状态栏。
- 备选：切歌时取消转换——需要按每次转换创建独立 context，且转换产物仍可复用为缓存；先用世代号保证状态正确，改动最小。

## Risks / Trade-offs

- 旧转换进程仍会在后台跑完（最多到超时/退出取消）；产物留在临时目录，退出时随 tmpDir 清理，不影响正确性。
- 现有测试直接构造 `chip8DoneMsg{}` 零值 `gen`，与零值 `chipGen` 相等，保持兼容。
