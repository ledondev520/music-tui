# 分组视图导出 M3U 与跨会话搜索历史

## Why

专辑/艺术家分组视图目前只能整组入队、播放或加入歌单，不能把选中分组直接导出为 M3U 播放列表（成熟音乐管理器的常见操作）；全部分组逐个导出也需要命令行替代。另一方面，搜索查询历史目前仅保存在会话内存中，应用重启后丢失，用户反复输入相同查询成本高；也没有命令行方式清理该历史。

## What Changes

- 分组视图新增 `w`（`library.export_group_m3u`）：把选中分组的曲目按组内顺序写出到 `<数据目录>/exports/<分组名>.m3u`（专辑视图为 `<艺术家> - <专辑>`，艺术家视图为艺术家名；未知名称使用本地化未知标签），文件名经 `SanitizeFilename` 处理，状态栏显示导出路径。
- 分组视图新增 `W`（`library.export_all_groups_m3u`）：把当前视图的所有分组各写一个 M3U 文件到 `<数据目录>/exports/`，不覆盖已有文件（重名追加 `-2`、`-3` 后缀），状态栏显示导出分组数与目录。
- 搜索查询历史持久化到设置键 `search_history`（JSON 字符串数组，去重保留最近 50 条）：提交搜索时写入，启动时恢复；格式非法时回退为空历史。新增共享的 `store.DecodeSearchHistory` / `store.EncodeSearchHistory`。
- 新增 CLI `--clear-search-history`（支持 `--dry-run` 预览 `Would clear N search history entries`），只删除 `search_history` 设置。

## Capabilities

- `keybinding-system`：分组视图 `w` / `W` 键位。
- `library-browsing`：分组导出 M3U 与搜索历史持久化。
- `cli-launcher`：`--clear-search-history` 命令行模式。

## Impact

- 代码：`internal/store/settings_keys.go`、新增 `internal/store/search_history.go`、`internal/tui/keymap.go`、`internal/tui/groups.go`、`internal/tui/actions_playlist.go`、`internal/tui/update.go`、`internal/tui/i18n.go`、`internal/tui/keys_search.go`、`internal/tui/new_app.go`、`cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_data.go`、`cmd/music-tui/main.go`。
- 文档：`README.md`、`CHANGELOG.md`。
- 不受影响：已有导出的文件名/行为、队列/最近/最常播放/重复曲目/收听统计浮层、命令行其他模式；删除或损坏 `search_history` 设置只影响历史回退列表。

## Non-Goals

- 不新增搜索历史的 TUI 清除键位；不改变搜索语义与分词规则；不导出歌单列表（已有 `w`/`W`）。
