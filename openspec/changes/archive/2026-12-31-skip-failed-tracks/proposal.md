# Proposal: skip-failed-tracks

## Why

自动前进（`playback.next` `n` 与曲终自动切歌）遇到无法打开或解码的曲目（文件被移走/损坏）时，`playResultMsg{err}` 只显示 `Playback failed: …` 并停在原地；队列首项缺失可播放性时 `n` 会反复失败。成熟播放器（cmus 的 continue、mpv 播放列表前进）在前进遇到坏文件时自动跳到下一首可播放曲目。手动选曲失败保持原有「之前正在播放的曲目继续播放」的契约不变。

## What Changes

- `playback.next`（`n`）与曲终自动前进（`cmdAdvance`）选中的曲目播放失败时，SHALL 自动继续尝试后续候选（先队列、再当前列表按播放模式顺序），同一曲目在一次连续失败链中最多尝试一次（单曲循环不会无限重试）；全部候选失败时停止并显示本地化错误提示，清空失败记录。
- 手动选曲失败行为不变（不自动跳过、原播放保持）。
- 规格：`playback-control` 新增「自动前进失败跳过」需求；README 功能表补充。

## Capabilities

- `playback-control`

## Impact

- `internal/tui/actions_playback.go`、`update.go`、`state.go`/`model.go`（失败尝试集合与 `playResultMsg` 字段）；新增 `skip_failed_tracks_test.go`。
