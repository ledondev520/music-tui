## Why

`scanDoneMsg` 处理曲库重扫结果时用 `filteredPos(currentTrack.ID)` 判断当前播放曲目是否已从曲库移除。当曲目仍在完整曲库中、只是被当前搜索过滤或格式偏好（如「仅无损」）隐藏时，`filteredPos` 返回 -1，代码会把它误判为「曲目已从曲库移除」：停止播放、清空歌词/收藏/8-bit 状态并提示已移除。而会话恢复路径（`cmdRestoreSession`）明确按完整曲库按 ID 查找，允许曲目被过滤隐藏；重扫不应因此打断播放。

## What Changes

- `scanDoneMsg` 分支先按完整曲库判断是否存在：用 `trackPos(id) >= 0` 判定曲目仍在曲库；仍在曲库时保留播放，仅当其在过滤列表可见时更新 `cursorPos`；只有完整曲库中不存在时才执行停止与清理。
- 新增测试：当前播放曲目被格式偏好/搜索隐藏但仍在曲库时，重扫后继续播放、保留状态且不提示已移除；曲目真正从曲库消失时仍停止并清理。
- 更新 `library-ingestion` / `playback-control` 规格，补充满滤下重扫保持播放的场景。

## Capabilities

- `library-ingestion`：曲库重扫仅在当前播放曲目确实不在完整曲库中时停止播放与清理状态。
- `playback-control`：被过滤/格式偏好隐藏的当前播放曲目不应因重扫被中断。

## Impact

- 文件：`internal/tui/update.go`、`internal/tui/update_test.go`。
- 不受影响：正常可见曲目的光标重定位、曲目真正移除时的清理。
