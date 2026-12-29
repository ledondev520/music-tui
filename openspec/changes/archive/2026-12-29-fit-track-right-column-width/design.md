## Context

`renderSharedTrackList`、`renderPlaylistAddPanel` 使用 `const rightColW = 10`，`padLeft(rightText, 10)` 对超过 10 列的文本原样返回，`midAvail` 也未扣除多出的列。`tickMarquees` 同样使用常量 10 计算跑马灯宽度。

## Decisions

- 在 `LibraryState` 增加 `trackRightColMaxW` 缓存，由 `rebuildTrackPos()`（曲目集合变更时调用）统一计算：遍历 `a.tracks` 取 `t.Format()+" "+formatDuration(t.Duration)` 的显示宽度最大值，下限 10。
- 渲染时 `rightColW := min(max(10, a.trackRightColMaxW), innerW-leftFixW-4)`，保证中间列至少 4 列且窄终端下不会挤出面板。
- 修改/替换曲库后 `rebuildTrackPos` 自动更新缓存，不需要额外失效逻辑。
