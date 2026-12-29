## Why

`Store.InsertTrackAt` 以「数值 position」作为插入点并把 `position >= p` 的行整体 +1，而 TUI 撤销移除时传入的是曲目在列表中的**显示下标**（`trackCursor`）。歌单经过多次移除后 `playlist_tracks.position` 存在空洞（例如 `[0,2,5]`），数值位置与显示下标不再一致：

- 复现：歌单 A、B、C 依次移除 A 后剩 B(1)、C(2)；再移除 C 并以显示下标 1 撤销 → `UPDATE position >= 1` 把 B 从 1 推到 2，C 插入 1，得到 C、B，而原顺序应为 B、C。
- 同理 `[0,2,5]` 移除末尾曲目后以显示下标 2 撤销，会把剩余位于 2 的曲目推到插入项之后。

## What Changes

- `InsertTrackAt` 改为按**顺序下标**语义插入：在事务内读取有序 track_id 列表，将新曲目插入到夹紧后的下标处，并像 `MoveTrack` 一样把该歌单所有 position 重写为 `0..n`，同时消除位置空洞。
- 新增测试覆盖「多次移除产生空洞后撤销原位恢复」以及插入后 position 连续为 `0..n`。
- 更新 `playlist-management` 规格的撤销需求，明确存在位置空洞时撤销仍恢复到原显示顺序。

## Capabilities

- `playlist-management`：撤销移除在位置空洞场景下恢复原顺序。

## Impact

- 文件：`internal/store/playlist.go`、`internal/store/playlist_test.go`、`openspec/specs/playlist-management/spec.md`（通过 delta）。
- 不受影响：`AddTrackToPlaylist` 的 `MAX(position)+1` 追加语义（仍保持单调不冲突）、`MoveTrack`、TUI 撤销状态结构与 5 秒窗口。
