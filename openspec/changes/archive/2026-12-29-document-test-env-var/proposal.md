# Proposal

## Why

`internal/audio/player_test.go` 在未设置 `MUSIC_TUI_TEST_MP3` 时回退到作者本机的绝对路径，且包含个人目录与曲目信息；对开源仓库既无意义又暴露私人路径。README 也未说明该环境变量。

## What Changes

- 移除 `defaultTestMP3` 硬编码本机路径；未设置 `MUSIC_TUI_TEST_MP3` 时直接 `t.Skip`。
- 在 README 的“开发 / Development”段补充测试环境变量 `MUSIC_TUI_TEST_MP3` 说明与跳过行为。
- 不改变真实音频测试逻辑与其它测试。

## Capabilities

无。

## Impact

- `internal/audio/player_test.go`、`README.md`。
