# Design

- `TrackListContext` 加 `TotalDuration func() time.Duration`（nil 表示不显示，兼容测试手构上下文）。
- 本地列表：`func() time.Duration { for i := range a.trackListCtx tracks: sum a.filteredTrack(i).Duration }`？注意本地 `TrackAt` 已基于 `filteredIdxs`，实现时复用 `TrackAt` 遍历 `0..Count()-1` 求和，避免重复过滤逻辑；列表通常几百首，每帧 O(n) 可接受，且可用 `a.tracks` 直接访问。更简单：在 `context_local.go` 实现 `func() time.Duration { var d time.Duration; for i := 0; i < a.filteredLen(); i++ { d += a.filteredTrack(i).Duration }; return d }`；`context_playlist.go` 实现 `for i := 0; i < a.playlistViewLen(); i++ { d += a.playlistTrackAt(i).Duration }`。
- `renderSharedTrackList`：`totalDur := 0; if ctx.TotalDuration != nil { totalDur = ctx.TotalDuration() }`；`durSuffix := formatQueueTotalDuration(totalDur)`；若非空，`durText := fmt.Sprintf(T("track_list_total_duration"), durSuffix)`（`" · %s"`），宽度 `durW := strWidth(durText)`，在 `countW` 之后计入 `usedW` 与裁剪判断，并与计数一起写入 `writeTrackListCount` 之后。色彩：在 fast 路径用 `writeStyled` 同 `overlay0` 普通文本；非 fast 路径用 `ansiStyled(durText, overlay0, "", false)`，与计数标注同色。为了简洁，直接写 `writeTrackListDuration(&sb, durText, overlay0)` 辅助，TrueColor/Ascii 直写，其它走 ansiStyled。
- 渲染顺序：`title + count + durationText + filterChip + rightAnnotation [+ gap + playStatus]`；所有宽度计算（`usedW`、`remainW`）包含 `durW`。
- 头部空间不足时：现有 `clipToWidth(hb.String(), innerW)` 兜底；快速路径仅在 `strWidth(title)+countW+durW+... <= innerW` 时直写，否则走 clip 路径。
- 队列浮层与最近/最常播放浮层不在本轮范围（队列已有总时长）。
- i18n：新增 `track_list_total_duration` EN `" · %s"`、ZH `" · %s"`。
- Golden：头部多出 ` · 0:0X` 的用例刷新（`normal`、`zh-normal`、`search`、`playlist-tracks`、`collapsed`、`album-groups` 使用 shared list 的头部；`playlist-list` 不走此头部）。使用 `-update-golden` 生成并检查 diff。

## Verification

- 新增 `internal/tui/track_list_duration_test.go`：本地列表与歌单曲目头部包含总时长（EN/ZH）；过滤后仅统计可见曲目；空列表不显示；时长 ≥1h 使用 `h:mm:ss`；窄宽度裁剪不超宽。
- 刷新 golden；全套门禁；`openspec validate --all --strict`。
