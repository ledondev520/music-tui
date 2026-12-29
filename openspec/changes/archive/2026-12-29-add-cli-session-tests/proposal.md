## Why

`cmd/music-tui` 中 `loadSession` 与 `resolveMusicDir` 覆盖率为 0%，`main` 为 0%；`loadSession` 负责把 `settings` 表中的十项会话状态还原为 `tui.SessionState`，错误解析回退与空会话分支没有任何回归保护。

## What Changes

- 为 `cmd/music-tui` 补充不启动 TUI 的单元测试：
  - `loadSession`：空 DB 返回默认音量 1.0、无 LastTrackID；完整字段映射（ID/位置/WasPlaying/音量/模式/Lo-Fi/p2chip 选项）；非法数字字符串回退默认值；`was_playing != yes` 视为未播放。
  - `resolveMusicDir`：显式参数优先；无参数且 `$HOME/Music` 不存在时返回 `.`。
- 不改生产代码与公开 CLI 行为。

## Impact

- 能力：`cli-launcher` / `settings-session` 行为契约不变，仅补测试；`skip_specs: true`。
- 文件：`cmd/music-tui/main_test.go`。
