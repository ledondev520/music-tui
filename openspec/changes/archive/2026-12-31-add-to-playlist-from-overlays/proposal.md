# Proposal: add-to-playlist-from-overlays

## Why

曲目列表视图里 `a`（`library.add_to_playlist`）可以把光标曲目加入歌单，但队列浮层（`4`）、最近播放浮层（`5`）与最常播放浮层（`6`）目前没有该动作：在队列里听到一首想收藏进歌单的曲目，必须关闭浮层、回到列表找到它再按 `a`。成熟播放器（cmus、ncmpcpp、Spotify 的队列/最近播放页）都在播放队列与历史列表行上直接提供「加入歌单」。分组视图已在上一轮把 `a` 扩展为整组加入，本轮把同一物理键扩展到三个浮层，保持「`a` = 加入歌单」的一致语义。

## What Changes

- `library.add_to_playlist` 绑定作用域扩展：在队列浮层、最近播放浮层与最常播放浮层作用域把 `a` 解析为 `library.add_to_playlist`。按 `a` 以上述浮层光标选中行（过滤生效时按显示行）的曲目为目标打开现有「添加到歌单」浮层；选择已有歌单确认时按单曲加入流程追加，按 `N` 新建歌单流程一致，取消不改动任何歌单。队列浮层选中条目在曲库中已缺失时显示本地化提示并不打开浮层；最近/最常播放浮层选中曲目不在曲库时无操作。
- 浮层 footer 槽位不变；帮助浮层与 README 生成键位表列出这些作用域的 `a` 绑定。
- 规格：`keybinding-system` 新增「浮层加入歌单键位」需求；`playlist-management` 新增「浮层曲目加入歌单」需求。

## Capabilities

- `keybinding-system`
- `playlist-management`

## Impact

- `internal/tui/keymap.go`（`actionAddToPlaylist` scopes 增加三个浮层作用域）、`queue.go`、`recent.go`、`top_played.go`（新 `actionAddToPlaylist` 分支复用 `openAddToPlaylistOverlay`）。
- 新增测试 `overlay_add_to_playlist_test.go`；帮助 golden 与 README 键位表刷新。
