## Context

`PlayMode` 是 `int` 持久化在 settings 表；`RetroIdx` 同样以 int 保存。`loadSession` 通过 `atoi` 解析，成功则原样放入 `SessionState`。

## Decisions

- 新增 `clampPlayMode(m playMode) playMode`：`m < 0 || m >= playModeCount` → 0（顺序）。
- 新增 `clampRetroIdx(idx int) int`：`idx < 0 || idx >= audio.RetroPresetCount` → 0（关闭）；合法值原样返回，与 `audio.Player.SetRetroPreset` 的范围一致。
- 在 `NewApp` 构造 `PlaybackState` 前对 `mode`/`rIdx` 应用夹紧，再传给 `player.SetRetroPreset`。
- 备选：在 `loadSession` 中校验——`SessionState` 也可能来自测试或其他调用方，在 `NewApp` 入口夹紧覆盖所有来源。

## Risks / Trade-offs

- 无：合法值与现有行为完全一致。
