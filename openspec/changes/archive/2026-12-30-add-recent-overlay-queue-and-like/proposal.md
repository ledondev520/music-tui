# Proposal: add-recent-overlay-queue-and-like

## Why

最近播放浮层目前只能回放选中曲目或清空历史。用户在历史里看到想听的歌时，常想直接把它加入播放队列（下一首/队尾）或收藏到 Favorites，而不必退出浮层回到 Local/歌单列表里重新定位。成熟播放器（cmus、ncmpcpp、Spotify）的队列/历史视图都支持就地入队与收藏。现有曲目列表的 `queue.append`（`e`）、`queue.insert_next`（`E`）与 `library.like`（`L`）行为已定义在共享引擎与 `queue.go`，只需在最近播放浮层复用同一语义。

## What Changes

- 最近播放浮层作用域 `overlay.recent` 新增绑定：`queue.append` → `e`、`queue.insert_next` → `E`、`library.like` → `L`（与曲目列表一致）；动作作用于浮层光标选中的历史曲目。
- 入队复用现有队列去重/提示语义：已在队列显示 `queue_duplicate`，加入成功显示 `queue_added_next` / `queue_added_back` 2 秒状态提示；曲目已不在曲库时不入队。
- 收藏复用 `cmdToggleFavorite`：切换 Favorites 成员并显示现有 `favoriteChangedMsg` 反馈；正在播放曲目的 `isFavorite` 由既有消息更新；浮层不关闭。
- 浮层 footer 在非空历史时补充入队提示（保持 `Esc` 最后）：`{replay.play_selected, queue.append, library.like, replay.clear, replay.close}`；空历史仍只显示关闭。
- 规格：`playback-history` 新增「最近播放浮层的入队与收藏」；`keybinding-system` 的最近播放键位要求补充 `queue.append` / `queue.insert_next` / `library.like` 在浮层内解析。

### Non-Goals

- 不新增动作 ID 或键位；复用已有的 `queue.append`、`queue.insert_next`、`library.like`。
- 不改共享曲目列表引擎、队列结构与 Favorites 存储。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-history`: 浮层内入队与收藏交互。
- `keybinding-system`: 浮层作用域键位解析。

## Impact

- `internal/tui/keymap.go`: 为 `scopeOverlayRecent` 追加 `queue.append`/`queue.insert_next`/`library.like` 的 scope。
- `internal/tui/recent.go` / `internal/tui/queue.go`: 浮层动作处理复用入队与收藏命令。
- `internal/tui/keymap_display.go`: `footerSlots[scopeOverlayRecent]` 更新；README 生成表由 `go generate ./...` 回填。
- 测试：`recent_test.go` 新增入队/收藏/重复/缺失/空历史 footer 用例；golden 仅 footer 文案变化（需刷新）。
- `openspec/specs/playback-history/spec.md`、`openspec/specs/keybinding-system/spec.md`、`CHANGELOG.md`。
