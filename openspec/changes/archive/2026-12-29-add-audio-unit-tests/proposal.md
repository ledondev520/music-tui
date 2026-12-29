## Why

`internal/audio` 当前覆盖率仅 0.7%：除初始化失败路径外，`retroProcessor`、`retroParams`、`volumeDB`、`LocalSource.Open` 等纯逻辑全部未测，只能依赖真实声卡与本地音频文件。行为回归（例如 Lo-Fi 系数或 format 分发）没有稳定的本地验证手段。

## What Changes

- 为 `internal/audio` 添加不依赖声卡与实测音频文件的单元测试：
  - `retroProcessor.Stream` 的旁路（holdLen≤1）与采样保持/低通行为；
  - `retroParams` 边界（targetRate≤0、≥ outputRate、holdLen 下限）；
  - `volumeDB` 线性到 dB 映射（0 → −3 dB，0.5 → −2 dB，1.0 → −1 dB，2.0 → 1 dB）；
  - `retroTargetRate` / `RetroPresetRate` 越界与预设表；
  - `LocalSource.Open` 对未知扩展名、缺失文件、损坏文件返回错误。
- 不改动生产代码与公开 API。

## Impact

- 能力：`audio-effects` / `playback-control` 的行为契约不变，纯测试补齐；`skip_specs: true`。
- 文件：`internal/audio/player_test.go`（新增测试），`internal/audio/source_test.go`（新建）。
