# 收听统计浮层组行可选与组操作

## Why

收听统计浮层的 Top artists 与 Top albums 区块此前只是只读文本，`j`/`k` 光标只覆盖 Top tracks 行。用户看到最常播放的艺术家或专辑后，无法直接播放整组、整组入队、导出整组 M3U、把整组加入歌单或收藏整组，只能回到分组视图重新定位。成熟播放器的统计页通常允许在聚合行上直接执行播放或入队。

## What Changes

- 收听统计浮层的光标扩展为覆盖 Top tracks、Top artists 与 Top albums 三组行（Top genres 行保持只读、不可选中）：`j`/`k`/`g`/`G`/PageUp/PageDown 在线性可选中行间移动并自动滚动到可见位置，选中行使用与 Top tracks 相同的选中样式。
- 组行（艺术家/专辑）支持与 Top tracks 同键位的操作：`Enter` 以该组全部已加载曲目替换当前曲目列表并从首曲播放并关闭浮层；`e` / `E` 将整组未入队的曲目追加队尾 / 下一首播放（整批入队纳入 5 秒 `u` 撤销，全部已在队列时提示无新增）；`w` 导出该组已加载曲目为 M3U（专辑名 `<艺术家> - <专辑>`，艺术家名 `<艺术家>`）；`a` 把整组曲目加入歌单；`i` 查看该组首曲的曲目信息；`L` 切换收藏：组内任一曲目已收藏则移出整组收藏，否则把未收藏成员全部加入收藏。
- 组内曲目口径与收藏标记、聚合排行一致（清理后的艺术家名回退专辑艺术家；专辑按专辑名与艺术家组合，大小写不敏感）。

## Capabilities

- `playback-history`：收听统计浮层导航与组行操作。
- `playback-queue`：收听统计组行整批入队纳入队列撤销。

## Impact

- 代码：`internal/tui/listening_stats.go`、`internal/tui/render_listening_stats.go`、`internal/tui/keys.go`（`L` 组行收藏分支）、`internal/tui/actions_playlist.go`（整组收藏消息与命令）、`internal/tui/update.go`、`internal/tui/i18n.go`、`internal/tui/state.go`。
- 文档：`README.md`、`CHANGELOG.md`。
- 不受影响：`--listening-stats` CLI 输出、聚合算法、其他浮层、Top genres 行（仍只读）。

## Non-Goals

- 不改动聚合算法与排行；不新增键位；不改变收听统计搜索过滤语法。
