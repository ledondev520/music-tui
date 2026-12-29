## Why

`GetPlaylists` 以 `ORDER BY p.created_at ASC` 取出歌单列表，而 `created_at` 以秒为精度存储；`EnsureFavorites` 把内置收藏歌单的 `created_at` 固定写成 0。若用户在同一秒内创建多个歌单，或者 `created_at` 相同（包括收藏歌单与其他记录时间戳相等），SQLite 对并列行的返回顺序不确定，歌单列表在两次加载之间可能改变顺序，进而让保存/恢复的 `playlist_cursor` 指向不同歌单。这与曲库排序采用的「并列键稳定」原则不一致。

## What Changes

- `GetPlaylists` 的 `ORDER BY` 增加稳定的次级排序键：`ORDER BY p.created_at ASC, p.rowid ASC`（SQLite 默认 rowid 按插入顺序递增；收藏歌单先插入时仍排最前）。
- 新增测试：同一 `created_at` 下歌单按插入顺序稳定返回；多次调用顺序一致；收藏歌单保持首位。
- 更新 `playlist-management` 规格，补充同秒创建的歌单顺序稳定场景。

## Capabilities

- `playlist-management`：歌单列表顺序在相同创建时间下稳定且与插入顺序一致。

## Impact

- 文件：`internal/store/playlist.go`、`internal/store/playlist_test.go`。
- 不受影响：不同创建时间下的既有顺序、歌单计数、歌单内曲目排序。
