# Proposal: sort-added-date

## Why

本地曲库排序已支持 艺术家/专辑、标题、专辑、年份、时长、格式六种（`o` 循环），但无法按“最近添加”浏览新入库曲目；`tracks.added_at` 列已存在并持续记录，只需暴露到 `Track` 并增加排序模式。成熟音乐库普遍提供 Recently Added 排序。

## What Changes

- `library.Track` 新增 `AddedAt time.Time`；曲库查询（`AllTracks`、`GetPlaylistTracks`、`RecentTrackEntries`、`TopPlayedTracks`）同时读取 `added_at`（Unix 秒）。
- 新增 `library.SortRecentlyAdded`（最新添加在前，缺失时间排最后，同时间回退默认艺术家/专辑序），`SortOrderKey`/`ParseSortOrder`/`NextSortOrder` 接入；本地曲库 `o` 循环新增该模式并持久化，歌单 `o` 排序同样支持。
- README 与排序名称本地化（"Recently added"/"最近添加"）。

### Non-Goals

- 不新增数据库迁移（`added_at` 自 v1 已存在）；不改歌单手动排序持久化语义。

## Capabilities

- `library-browsing`

## Impact

- `internal/library/sort.go`、`internal/library/track.go`、`internal/store/db.go`、`playlist.go`、`history.go`、`internal/tui/model.go`。
