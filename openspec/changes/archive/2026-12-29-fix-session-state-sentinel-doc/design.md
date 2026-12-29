## Context

`SessionState` 由 `cmd/music-tui.loadSession` 构造并传给 `tui.NewApp`；手工构造时 `Volume` 零值按静音处理。

## Decisions

- 仅补注释，字段与类型不变。
