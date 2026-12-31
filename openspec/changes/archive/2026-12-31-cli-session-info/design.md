# Design: 命令行输出已保存的会话状态

## 关键决策

- **复用 `loadSession(st)`**：命令行已存在 `loadSession`（返回 `*tui.SessionState`，含 Volume 负值哨兵、PlayMode、RetroIdx、Chip8Options、QueueIDs）。`--session` 直接基于它输出，与 TUI 启动恢复读的是同一份字段，不会漂移。
- **曲目解析**：用 `last_track_id` 在 `st.AllTracks()` 中查找；找不到（已删除）时 `last_track` 为 null，`last_track_id` 仍原样输出。文本中 `Artist - Title` 用 `cliTrackArtist` + `DisplayTitle`。
- **音量哨兵**：`Volume < 0` 时文本打印 `-`、JSON 打印 `null`；否则数字。
- **位置格式**：文本用现有 `formatTotalDuration(time.Duration(ms)*time.Millisecond)`；JSON 为 `position_ms`。
- **`was_playing`**：直接从 settings 的 `KeyWasPlaying == ValWasPlayingYes` 读取（SessionState.WasPlaying 同语义）。

## 备选方案

- 复用 `--list-settings` 并让用户自己解析：键繁多且 track ID 不可读，放弃。
