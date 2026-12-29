## Context

`adjustVolume(delta)` 直接 `volume = clampVolume(volume + delta)`。`toggleMute` 把当前音量存入 `preMuteVolume` 并把 `volume` 置 0；静音后 `+` 只得到 0.1，且 `preMuteVolume` 未被清除，随后取消静音会恢复到旧值，使音量出现意外跳变。

## Decisions

- 在 `adjustVolume` 开头处理静音态：`delta > 0` 且 `volume == 0 && preMuteVolume > 0` 时恢复 `preMuteVolume` 并清零；`delta < 0` 时无操作（保持静音，符合“已经静音，调小无意义”的直觉）。
- 静音态下没有任何 `preMuteVolume`（例如启动时恢复为 0）则沿用普通步进，行为不变。
- 不改 `toggleMute` 的既有往返语义。
