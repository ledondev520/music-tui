# Design

- `keymap.go`: `actionTrackInfo` 的 scopes 追加 `scopeOverlayQueue`、`scopeOverlayRecent`、`scopeOverlayTopPlayed`。核对：三浮层无 `i` 绑定；`overlay.queue` / `overlay.recent` / `overlay.top_played` 的 `i` 不会与 `overlay.help`（`actionCancel`）或 `overlay.info`（`actionInfoClose`）冲突，因为作用域栈按优先级取首个匹配，`overlayHelp`/`overlayInfo` 位于浮层之上时优先。
- `globalAction` 的 `actionTrackInfo` 分支：打开 `overlayInfo` 前先把 `infoOverlayTrackID` 置为 `infoTarget()?.ID`，再调用 `cmdLoadTrackStats`；若目标为空则不设置。
- 新辅助：`queueCursorTrack()` 按 `queueIDAt(a.cursor)` 返回曲库中仍存在的 `library.Track` 指针（缺失/空返回 nil）；`recentCursorTrack()` 已有；`topPlayedCursorTrack()` 已有。
- `infoTarget()` 顶部：若 `a.infoOverlayTrackID != ""` 且 `trackByID` 可找到则直接返回该曲目（信息浮层打开时捕获值优先）；否则在 `activeOvl == overlayQueue` 时返回 `queueCursorTrack()`，`overlayRecent` 返回 `recentCursorTrack()`，`overlayTopPlayed` 返回 `topPlayedCursorTrack()`；其余既有逻辑不变（本地/歌单/分组/回退当前播放）。
- `closeOverlay()` 在 `overlayInfo` 关闭路径清空 `infoOverlayTrackID`（与 `closeOverlay` 里其他清理一致）；`actionHelp` 保留 `overlayBeforeHelp = overlayInfo` 现有机制，返回信息浮层时 `infoOverlayTrackID` 仍有效。
- `renderInfoOverlay()` 使用 `infoTarget()` 无需改动（已统一）。
- 无需新 i18n 键；README 生成表与帮助 golden 自动包含新行。

## Verification

- 新增 `internal/tui/overlay_track_info_test.go`：三个浮层 `i` 解析为 `library.track_info`；在各浮层按 `i` 打开信息浮层并渲染选中行曲目（含过滤态）；队列缺失条目无操作；帮助覆盖后返回信息浮层；关闭信息浮层后 `infoOverlayTrackID` 清空；footer 槽位不变。
- 全套门禁 + `openspec validate --all --strict`。
