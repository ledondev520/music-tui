## Why

歌单内移除中间曲目后，`playlist_tracks.position` 出现空洞（例如移除 position 0 后剩余 1、2）。TUI 追加新曲目时以 `PlaylistTrackCount` 作为 append position（`cmdAddTrackToPlaylist`、`cmdToggleFavorite`），得到 2，与现有曲目的 position 2 冲突。`GetPlaylistTracks` 只按 `position ASC` 排序，SQLite 对相同 position 按 rowid 顺序返回，因此追加的曲目可能排到被移除位置之前或顺序不稳定（实际复现：移除首项后追加 `d`，`c` 与 `d` 同为 position 2）。

## What Changes

- `Store.AddTrackToPlaylist` 在插入前于同一事务内将 position 归一化为 `MAX(position)+1`（当目标位置被占用或越界时）；保留显式 `position` 参数语义，调用方传入的 count 不再产生重复位置。
- 新增测试：移除中间/首项后追加曲目，断言 `GetPlaylistTracks` 顺序严格为追加在最后且 `position` 无重复。
- 更新 `playlist-management` 规格，明确「移除后追加 SHALL 追加到歌单末尾，不因 position 空洞产生重复位置或乱序」。

## Capabilities

- `playlist-management`：新增「追加位置唯一性」需求。

## Impact

- 文件：`internal/store/playlist.go`、`internal/store/playlist_test.go`、`openspec/specs/playlist-management/spec.md`（通过 delta）。
- 不受影响：`MoveTrack`、`InsertTrackAt`、移除撤销恢复、TUI 命令签名。
