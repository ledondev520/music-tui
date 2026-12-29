## Why

在「添加到歌单」浮层的内联新建歌单输入态按 `Esc` 取消时，只退出输入态回到歌单选择列表，且 `ovlNewTrackID` 残留在状态中；按两下 `Esc` 才能关闭浮层，保留的临时曲目 ID 也不会被清理。

## What Changes

- 内联新建歌单输入态取消（`Esc`）时，清空 `ovlNewTrackID` 并直接关闭整个「添加到歌单」浮层。
- 更新 playlist-management 规格：取消新建歌单关闭浮层并清除暂存曲目目标。
