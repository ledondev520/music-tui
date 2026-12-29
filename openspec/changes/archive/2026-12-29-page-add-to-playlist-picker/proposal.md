## Why

「添加到歌单」浮层在歌单数量较多时只能逐行上下移动光标，缺少与队列浮层、歌单列表一致的首页/末页与整页翻页（`g`/`G`、`PgDn / Ctrl+D`、`PgUp / Ctrl+U`）按键，长列表定位效率低且与同一浮层层级的导航不一致。

## What Changes

- 在「添加到歌单」浮层 scope 绑定并实现 `g` 跳到首项、`G` 跳到末项、`PgDn / Ctrl+D` 与 `PgUp / Ctrl+U` 按浮层可见正文高度翻页，并保持选中项可见。

## Capabilities

- `keybinding-system`（修改）
- `playlist-management`（修改）

## Impact

- 修改 `internal/tui/keymap.go` 注册表、`internal/tui/keys_playlist.go` 浮层导航处理、相关测试、帮助浮层与 README 生成表。

## Non-Goals

- 不改变已有上下移动与确认/新建/取消行为。
- 不改变其他浮层的导航绑定。
