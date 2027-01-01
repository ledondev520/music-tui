## Why

歌词偏移目前只有微调：全屏与曲目列表里 `[` / `]` 每次 ±0.5 秒，以及 CLI `--lyrics-offset <path> --offset-ms <n>` 与 `--clear-lyrics-offsets`（清空全部）。用户把某首歌调偏了之后，想把当前曲目偏移归零只能反复按 23 次 `]` 或 `[`，且 TUI 内没有“重置当前曲目偏移”的动作；离线查看偏移的工具也缺少按曲目定位的提示。新增 TUI 动作 `lyrics.reset_offset`（绑定 `0`? 已被数字键 1-8 占用，`ctrl+0`? 检查未占用后取 `r`? 已被 Lo-Fi 占用 → 选 `ctrl+e`? 未占用但语义不明）。参考成熟播放器（mpv `r` reset、PotPlayer 偏移归零按钮）：在歌词相关作用域提供 `Ctrl+0`？Bubble Tea 对 ctrl+0 支持不稳定。可选键：`=`? 已用于音量。采用 `+`? 音量。用 `ctrl+g`? 搜索输入已用。选 `ctrl+t`? 时间。最终采用**大写 `Z`**（未占用，便于记忆 reset Zero），作用域 `scopeFullscreen` 与 `scopeTracklist`（与 `[`/`]` 一致）。

## What Changes

- `internal/tui/keymap.go`：新增 `actionResetLyricsOffset ActionID = "lyrics.reset_offset"`，绑定 `Z`，作用域与 `[`/`]` 一致（`scopeFullscreen`、`scopeTracklist`）。
- `internal/tui/lyrics_offset.go`：`resetLyricsOffset()`：当前无曲目时静默；无同步歌词时提示 `lyrics_offset_synced_only`；偏移已为 0 时仍提示 `lyrics_offset_status` 0.0s 但不写库；否则 `a.offset = 0`、`syncLyricsActive()`、删除持久化键（`st.DeleteSettings(lyricsOffsetKey(id))` 或写 `"0"`？删除键更干净且 `--list-lyrics-offsets` 不再列出），状态栏显示 `Lyrics offset reset`（新键 `lyrics_offset_reset`）。
- `internal/tui/keys.go`：`globalAction` 处理 `actionResetLyricsOffset`。
- `internal/tui/i18n.go`：`hint_offset_reset`、`action_reset_offset`、`lyrics_offset_reset` 中英文。
- 文档与测试：`go generate` 刷新 README 表格，golden help 刷新，README 歌词行；CHANGELOG；`internal/tui/lyrics_offset_reset_test.go`。

## Impact

- Affected specs: lyrics-playback
- Affected code: internal/tui/keymap.go, internal/tui/keys.go, internal/tui/lyrics_offset.go, internal/tui/i18n.go
