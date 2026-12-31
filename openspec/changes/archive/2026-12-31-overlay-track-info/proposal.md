# Proposal: overlay-track-info

## Why

曲目信息浮层（`i`，`library.track_info`）只在本地曲库、分组视图、歌单选曲目层可用。队列浮层（`4`）、最近播放浮层（`5`）与最常播放浮层（`6`）是同级列表，用户查看队列里某首或历史里某首的标签、路径与播放统计时只能关闭浮层回到列表重新定位。`i` 在三个浮层作用域当前未绑定（`i` 仅在 `overlay.info` 中作为关闭键、在 `overlay.help` 中作为取消键）。本轮把 `library.track_info` 扩展到三个浮层，并把「信息目标」统一为当前作用域的光标行。

## What Changes

- `library.track_info` 绑定作用域扩展：在队列浮层、最近播放浮层与最常播放浮层作用域把 `i` 解析为 `library.track_info`（`overlay.info` 内的 `i` 仍解析为关闭，帮助浮层保持 `overlay.cancel`）。
- 在浮层触发 `i` 时按上述浮层光标选中行（过滤生效时按显示行）确定信息目标：队列浮层按队列 ID（缺失条目时无操作）；最近播放浮层按 `recentTracks` 行；最常播放浮层按 `tpEntries` 行。打开信息浮层并异步加载该曲目的播放统计。
- 信息浮层渲染统一通过 `infoTarget()`（新增 `overlayInfoTrackID` 捕获打开时目标，避免浮层打开期间底层光标变化；`overlayInfo` 关闭后清除），`Esc`/`i`/`?` 关闭行为与现有帮助保留底层浮层一致：在信息浮层内按 `?` 选帮助后返回信息浮层，信息浮层关闭后回到原有浮层/视图不变（不恢复底层浮层，与从本地列表打开一致）。
- footer 槽位不变；帮助浮层与 README 生成键位表在三个浮层分组列出 `i`。
- 规格：`keybinding-system` 新增「浮层曲目信息键位」需求；`library-browsing` 新增「浮层查看曲目信息」需求。

## Capabilities

- `keybinding-system`
- `library-browsing`

## Impact

- `internal/tui/keymap.go`（`actionTrackInfo` scopes 扩展）、`keys.go`（`infoTarget` 新捕获 ID / 浮层光标获取）、`state.go` / `app.go`（`infoOverlayTrackID`）、`queue.go`（`queueCursorTrack` 辅助）。
- 新增 `overlay_track_info_test.go`；帮助 golden 与 README 键位表刷新。
