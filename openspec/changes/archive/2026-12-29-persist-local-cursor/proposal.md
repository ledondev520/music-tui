## Why

曲库本地 Tab 的光标位置（`cursorPos`）不随会话保存：重新启动后总是回到当前播放曲目所在位置或首行，用户在长列表中浏览到某处（未播放任何曲目或在其他 Tab 退出）后重启会丢失位置。成熟播放器（cmus、ncmpcpp、foobar2000 等）会记住列表光标位置。

## What Changes

- 新增设置键 `local_cursor`（`store.KeyLocalCursor`）；退出时 `saveSession` 写入当前 `cursorPos`。
- 启动时 `restorePreferences` 读取该值；`seedLibraryTracks` 在无会话曲目或会话曲目不在过滤列表时恢复并夹紧光标；若会话曲目存在且可见仍优先定位到播放曲目（与现有语义一致）。
- 更新 `settings-session` 规格「会话持久化 / 会话恢复」。
- 新增测试：保存/恢复光标往返、越界夹紧、会话曲目优先、非法值回退 0。

## Capabilities

- `settings-session`：持久化并恢复本地曲库列表光标。

## Impact

- 文件：`internal/store/settings_keys.go`、`internal/tui/app.go`、`internal/tui/new_app.go`、`internal/tui/new_app_test.go`、`internal/tui/update_test.go`（或新增测试）、`openspec/specs/settings-session/spec.md`（通过 delta）。
- 不受影响：歌单光标恢复（已有 `playlist_cursor`）、过滤逻辑、状态栏。
