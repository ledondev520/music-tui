## 决策

在 `settingsActivateField` 的格式偏好分支中按 `activeTab == tabPlaylist && depth == playlistDepthTracks` 选择 `syncPlaylistTrackMarquee()`，否则调用 `syncRowMarquee()`，与 `playResultMsg` 等位置的共享跑马灯同步约定保持一致。

## 备选方案

- 在 `renderSharedTrackList` 渲染时实时按光标取文本：会绕过跑马灯文本缓存并增加每帧开销，且改动面更大。

## 取舍

仅改一处条件分支，并补歌单曲目层级切换格式偏好的回归测试。
