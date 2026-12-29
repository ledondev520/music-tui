## Context

`handleAddCreateAction` 的 `actionCancel` 分支仅置 `overlayCreating = false`、失焦并清空输入框，`activeOvl` 保持 `overlayAddToPlaylist`，于是返回选择列表；`ovlTrackID` 也保留着打开浮层时的曲目 ID。

## Decisions

- 与 `actionCreateAndAdd` 的关闭流程保持一致：取消时调用 `closeOverlay()`（同时重置 `ovlScrollRow`）并清空 `ovlNewTrackID`。`ovlTrackID` 由每次打开浮层时重新赋值，保留不影响正确性，但 `ovlNewTrackID` 属于新建流程的临时状态，必须清除。
