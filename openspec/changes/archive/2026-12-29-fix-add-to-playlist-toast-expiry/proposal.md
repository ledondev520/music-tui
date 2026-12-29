## Why

在「添加到歌单」浮层确认加入歌单后，状态栏显示 `Added to %s` 提示，但 `handleAddToPlaylistAction` 的 `actionConfirm` 分支只设置 `statusMsg` 而没有设置 `statusMsgExpiry`。`tickMsg` 只在 `statusMsgExpiry` 非零且过期时清除状态消息，因此这条提示会一直留在状态栏直到被其他消息覆盖，与其余 2 秒自动清除的瞬态提示不一致（例如歌单曲目层移除的提示会设置过期时间）。

## What Changes

- `handleAddToPlaylistAction` 的 `actionConfirm` 分支设置 `statusMsgExpiry = time.Now().Add(statusMsgDuration)`，使「已加入」提示按标准时长自动清除。
- 新增测试：确认加入歌单后 `statusMsg` 与 `statusMsgExpiry` 均已设置，且过期 tick 后状态消息被清除。
- 更新 `app-shell` 规格，新增「瞬态状态栏提示自动清除」要求（覆盖加入歌单确认提示）。

## Capabilities

- `app-shell`：瞬态状态栏提示（含加入歌单确认）在标准时长后自动清除。

## Impact

- 文件：`internal/tui/keys_playlist.go`、测试文件。
- 不受影响：加入歌单的实际结果、浮层关闭行为与其他状态消息。
