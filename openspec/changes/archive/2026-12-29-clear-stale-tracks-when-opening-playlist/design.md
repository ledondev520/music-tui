## 决策

在 `handlePlaylistListAction` 的 `actionOpenPlaylist` 分支进入曲目层级时把 `plTracks` 置空、`trackCursor` 归零并同步选中行跑马灯。`playlistTracksLoadedMsg` 到达后会替换为新歌单曲目并夹紧光标，因此无需额外加载态字段。

## 备选方案

- 保留旧列表直到加载完成：即当前行为，会显示错误歌单的曲目。
- 新增加载中占位视图：需要额外状态与文案，超出本次缺陷范围。

## 取舍

清空旧曲目最直接，且与空歌单视图共用同一空状态渲染。
