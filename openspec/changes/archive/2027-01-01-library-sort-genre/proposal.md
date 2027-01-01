# Proposal: library-sort-genre

## Why

曲库排序已支持艺术家/专辑、标题、专辑、年份、时长、格式、最近添加七种，但缺少按曲风排序。曲目已保存 `Genre` 标签并可用于 `g:` 搜索与收听统计曲风排行，按曲风浏览是成熟音乐应用的标准排序维度，TUI 的 `o` 循环、设置面板的曲库排序字段、歌单/队列排序与命令行 `--sort-by` 都共享同一 `SortOrder` 枚举，补一种即可全链路生效。

## What Changes

- `library.SortOrder` 追加 `SortGenre`：按曲风名（大小写不敏感的 ASCII 折叠、清理显示文本）升序；缺失曲风的曲目排在最后；曲风相同时回退到默认艺术家/专辑排序保持确定性。键值 `genre`。
- 循环顺序：`SortRecentlyAdded` 之后进入 `SortGenre`，再回到 `SortArtistAlbum`（`o` 键、设置面板曲库排序字段、`--sort-by` 全部生效）。
- CLI `--sort-by` 接受 `genre`；shell 补全候选（`--sort-by`、`--sort-by-field`）与 `--help` 文档更新。
- 播放历史/最常播放 `--sort-by-field` 不新增（该路径为独立字段集合），`--sort-by-field` 错误文案保持不变。
- 双语标签 `sort_genre`（Genre / 曲风）。

## Capabilities

- `library-browsing`：修改「本地曲库排序切换」需求，加入曲风排序。
- `cli-launcher`：修改「曲库列表排序」需求，允许 `genre`。

## Non-Goals

- 不按曲风分组浏览（只新增排序）。
- 不改歌单/队列以外的行为；不新增设置键（排序键沿用 `sort_order`，值为 `genre`）。

## Impact

- `internal/library/sort.go`、`internal/tui/model.go`、`internal/tui/i18n.go`、`cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_common.go`、README、测试与规格。
