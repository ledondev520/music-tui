# Proposal: 歌单重命名拒绝重名与保留名

## Why
创建、复制、导入、合并歌单都通过 `uniquePlaylistName` 保证歌单名唯一，但 `RenamePlaylist` 直接 `UPDATE playlists SET name = ?`，可以把歌单改成已存在的名称（包括内置收藏的保留名 `favorites`）。重名会导致 `GetPlaylistByName` 只取首行、CLI 的 `--playlist-tracks` / `--rename-playlist` / `--delete-playlist` 等按名寻址命中错误歌单，TUI 歌单列表也无法区分。成熟应用/文件管理器在重命名时对已存在目标会拒绝并提示，而不是制造歧义。

## What Changes
- `internal/store/playlist.go`：`RenamePlaylist` 去除首尾空白后校验：名称为空、不区分大小写等于保留名 `favorites`、或已被其他歌单占用时返回错误且不修改数据库；重命名为自身当前名称（含空白差异）视为成功无改动；不允许重命名内置收藏（按 ID 拒绝）。
- `cmd/music-tui/main.go`：`--rename-playlist` 使用去除空白后的新名称，冲突/保留名/空白名称在真实执行与 `--dry-run` 下都以同样的可读错误退出 1（`--dry-run` 不再对非法目标打印 `Would ...`）。
- `internal/tui`：重命名冲突时 `cmdRenamePlaylist` 返回错误，`Update` 在状态栏展示本地化错误提示且歌单列表保持不变。
- 规格：`playlist-management`「歌单重命名」与 `cli-launcher`「歌单重命名命令行」补充冲突、保留名、空白与自身重命名的行为。

## Capabilities
- `playlist-management`：重命名校验与错误处理。
- `cli-launcher`：`--rename-playlist` 新名称规范化、冲突校验与 dry-run 校验保持一致。

## Impact
- `internal/store/playlist.go`、`internal/store/playlist_test.go`、`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、TUI 测试、`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变新建 / 复制 / 导入 / 合并时自动追加数字后缀的策略。
- 不改变重命名不改变歌单 ID、曲目与顺序的既有保证。
- 不引入大小写不敏感的唯一性（与现有 `GetPlaylistByName` 及 `uniquePlaylistName` 的精确匹配保持一致）。
