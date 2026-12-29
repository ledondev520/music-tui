## Why

`Player` 的状态机（Pause/Resume/TogglePause/SetVolume/SetRetroPreset/Stop）与失败路径（`PlaySource` 源打开失败、`CrossfadeToSource` 源打开失败）可在无音频设备环境验证，目前仍为 0% 覆盖；`NewPlayer` 的真实设备初始化在 CI 不可用，但这些纯状态与错误分支完全可以稳定测试。

## What Changes

- 新增 `internal/audio/player_state_test.go`：直接构造 `&Player{volume: 1.0}` 验证：
  - 空闲状态下 Pause/Resume/TogglePause 无副作用，State 保持 Stopped；
  - SetVolume 持久化到 `p.volume`（无流时不触碰 speaker）；SetRetroPreset 越界回落到 0；
  - Stop 在已停止状态下安全 no-op；
  - `PlaySource`/`Play` 对缺失文件与未知扩展返回错误且保持 Stopped；
  - `CrossfadeToSource` 源打开失败返回错误。
- 不改生产代码。

## Impact

- 能力：`playback-control` / `audio-effects` 行为契约不变，仅补测试；`skip_specs: true`。
- 文件：`internal/audio/player_state_test.go`。
