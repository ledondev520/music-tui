## Context

`playAt` 创建 `effects.Volume` 时使用 `Volume: volumeDB(p.volume), Silent: p.volume == 0`；`CrossfadeToSource` 为了淡入从 `-10 dB` 起步，单独构造 `effects.Volume`，但漏掉了 `Silent`。

## Decisions

- 抽取 `newCrossfadeVolume(streamer beep.Streamer, volume float64) *effects.Volume`，返回 `Volume: -10.0` 且 `Silent: volume == 0` 的对象。
- 在 `CrossfadeToSource` 的 `p.mu` 临界区内读取 `p.volume` 并调用该构造器；`targetVolDB` 仍在同一临界区读取。
- 淡入循环只修改 `Volume` 字段，不触碰 `Silent`，因此静音流在淡入后保持静音；非静音流保持可听。
- 若用户在淡入过程中调用 `SetVolume`，现有逻辑通过 `p.vol` 指针同步更新 `Volume` 与 `Silent`，与本修复兼容。

## Risks / Trade-offs

- 无：仅影响新流初始化时的静音标志。
