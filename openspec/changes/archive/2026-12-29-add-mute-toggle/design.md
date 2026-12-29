## Context

`PlaybackState` 已有 `volume` 字段与 `adjustVolume`；`render_player_mini.go` 的 `buildControls` 已经根据 `volume == 0` 渲染静音图标。媒体键映射要求 F11/F12 仍为音量增减。

## Goals / Non-Goals

- Goals：一次按键静音/恢复上次非零音量；键位、帮助与 README 由注册表生成自动同步。
- Non-Goals：不持久化单独的静音布尔值（静音状态在重启后按既有规则回退为默认音量 1.0）；不改动 F11/F12 行为。

## Decisions

- `PlaybackState` 增加 `preMuteVolume float64` 记录静音前音量；`toggleMute` 在 `volume > 0` 时保存并置 0，在 `volume == 0` 时恢复（若记录 ≤0 则回退 1.0）。
- `toggleMute` 内部复用 `a.applyVolume()`（设置 `a.volume` 并通知非 nil player），与 `adjustVolume` 共用同一路径。
- 键位 `M` 加入 `groupPlayback`，ShortRank 与其他播放动作并列；描述使用独立 i18n key `action_mute`，短标签 `hint_mute`，双语齐备。

## Risks / Trade-offs

- 若用户通过 `-` 将音量调到 0 后再按 `M`，会恢复到 `preMuteVolume` 或 1.0，而不是 0——符合“取消静音”的预期。
- golden 快照需随帮助浮层新增一行更新。
