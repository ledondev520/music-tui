## 决策

在 `refreshLocalizedUI` 末尾按 `activeTab == tabPlaylist && depth == playlistDepthTracks` 调用 `syncPlaylistTrackMarquee()`，否则调用 `syncRowMarquee()`，与格式偏好切换保持同一视图判断约定。

## 备选方案

- 渲染时实时重算选中行文本：破坏跑马灯滚动偏移缓存并增加每帧开销。

## 取舍

仅补一处已有刷新调用。
