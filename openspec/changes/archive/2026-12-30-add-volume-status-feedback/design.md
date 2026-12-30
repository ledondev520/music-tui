## Context

现有 `statusMsg` 字段配合 `statusMsgExpiry` 由 `tickMsg` 在 2 秒后清空；
`adjustLyricsOffset`、`queueAppend` 等动作都采用同一模式。

## Decisions

- 新增 `formatVolumeStatus`：`v == 0` → `T("volume_muted")`；`v > 1.0`
  → `fmt.Sprintf(T("volume_status"), "100%+")` 或直接用 `formatVolumePercent(v)`；
  由于 `formatVolumePercent` 已返回 `"80%"` / `"100%+"`，提示模板为
  `Volume %s` / `音量 %s`。
- 在 `adjustVolume` 末尾（实际改变了音量或从静音恢复的分支）以及
  `toggleMute` 末尾设置 `statusMsg` + `statusMsgExpiry`。静音时百分比为 0%，
  文案统一为 `Volume 0%` 即可（英文/中文都自然），不额外增键。
- 媒体键 `actionMediaVolUp/Down` 已调用 `adjustVolume`，自动获得反馈。

## Risks

- `adjustVolume` 在静音且下调时为 no-op，不应触发提示；只在分支内设置。
