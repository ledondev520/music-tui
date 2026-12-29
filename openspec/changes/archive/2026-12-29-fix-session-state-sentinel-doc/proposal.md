## Why

上一变更把 `SessionState.Volume` 的「未保存」哨兵改为 `-1`，但 `state.go` 中的字段注释仍只写 `Volume float64`，没有说明 `<0` 表示未保存、`0` 表示静音；`NewApp` 对零值 `SessionState{}` 的语义也随之改变（不再回退 1.0），文档与代码契约缺失。

## What Changes

- 在 `internal/tui/state.go` 的 `SessionState` 注释中说明 `Volume` 的取值范围与 `-1` 哨兵、`0` 静音语义，以及 `LastPositionMs`/`WasPlaying` 的零值含义。
- 不改生产逻辑。

## Capabilities

- 无行为变化；`skip_specs: true`。

## Impact

- 文件：`internal/tui/state.go`（仅注释）。
