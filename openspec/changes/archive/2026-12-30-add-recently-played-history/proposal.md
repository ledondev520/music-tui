# Proposal: add-recently-played-history

## Why

成熟音乐播放器（cmus、ncmpcpp、Spotify、Apple Music）都保留可回看的播放历史，让用户可以快速回到最近听过的曲目与歌单。当前 music-tui 只持久化「最后一首」，切换曲目或退出后无法回看之前播放了什么；用户只能靠记忆在 10k 曲库中重新搜索。播放历史是本地、离线、零外部依赖的功能，可直接复用现有曲目列表渲染与数据库基础。

## What Changes

- 新增 `play_history` 表（追加 migration v5），每次成功开始播放一首曲目时记录 `(track_id, played_at)`；同一曲目重复播放只保留最近一次（最近播放列表按曲目去重，最新在前），总条数上限 200 条（超出裁剪最旧记录）。
- 新增「最近播放」浮层：在任意主视图按 `5` 打开，显示最近播放的曲目（最近在前），支持逐行移动、首尾跳转、分页滚动、`Enter` 播放选中曲目并关闭浮层、`Esc`/`5` 关闭浮层；空历史时显示本地化空态。浮层行复用队列浮层的渲染风格（序号 + 标题 · 艺术家），选中行高亮，正在播放的曲目带播放标记。
- 曲库重扫删除曲目时同步清理指向已不存在曲目的历史记录（孤儿清理与现有 `playlist_tracks` 清理一致），显示列表时也通过 `INNER JOIN tracks` 跳过缺失曲目。
- 重放历史中的曲目 SHALL 记录到历史最前（重新打开时顺序更新）；播放失败的曲目 SHALL NOT 写入历史。
- 键位注册表新增 `scopeOverlayRecent` 作用域与对应动作绑定（`replay.open` → `5`，`replay.close` → `Esc`，`replay.play_selected` → `Enter`），README 生成表与帮助浮层自动同步。
- 新增双语（中/英）文案；更新 `app-shell`（浮层列表）与 `keybinding-system`（最终键位映射）规格，并新增 `playback-history` 能力规格。

### Non-Goals

- 不做「最近搜索」「最近加入歌单」「统计播放次数」等派生历史；本变更只记录并展示最近播放曲目。
- 不改变队列语义、不把历史写入队列或歌单。
- 不新增顶层 Tab（保持 `app-shell` 的「仅 Library 与 Playlists」约束），历史以浮层形式提供。
- 不修改版本号。

## Capabilities

### New Capabilities

- `playback-history`: 播放历史的记录时机、去重与上限、持久化、孤儿清理、浮层展示与交互。

### Modified Capabilities

- `app-shell`: 浮层集合新增最近播放浮层。
- `keybinding-system`: 最终键位映射与浮层作用域新增最近播放绑定。

## Impact

- `internal/store/db.go`: migration v5 新增 `play_history` 表与索引；`PruneMissing` 清理孤儿历史。
- `internal/store/history.go`（新增）: `RecordPlay`、`RecentTracks`、`ClearHistory` 等历史读写。
- `internal/tui/`: `model.go`（overlay/scope 常量）、`state.go`（历史状态与光标）、`keymap.go`（动作与绑定）、`keys.go`（`actionReplayOpen`/`actionReplayClose`/`actionReplayPlaySel` 分派）、`render_overlays.go`（`renderRecentOverlay`）、`render.go`（浮层渲染分派）、`update.go`（历史加载消息、`playResultMsg` 成功后记录）、`i18n.go`（双语文案）、`icons.go`（历史图标）。
- `README.md`: 由 `go generate ./...` 回填生成的键位表。
- `CHANGELOG.md`: `[Unreleased] ### Added` 条目。
- `openspec/specs/`: 新增 `playback-history`，修改 `app-shell` 与 `keybinding-system`。
