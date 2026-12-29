## Context

PCM WAV 头部固定 44 字节（RIFF/WAVE/fmt /data），beep/wav 可直接解码；`library.scannerDecoders` 与 `audio.decoders` 都注册了 `.wav`/`.wave`。

## Goals / Non-Goals

- Goals：无外部夹具、零网络、零声卡即可覆盖解码成功路径与时长换算。
- Non-Goals：不测试 MP3/FLAC/OGG 编码器；不触发 Speaker 播放。

## Decisions

- 手写 `writeTestWAV(t, path, samples, rate)`：16-bit mono PCM，按小端字节序写入 RIFF 头与样本数据。
- 时长断言用 `time.Duration` 范围（`SampleRate.D(samples)` 的精确值），避免浮点误差。

## Risks / Trade-offs

- 低风险：仅测试辅助代码。
