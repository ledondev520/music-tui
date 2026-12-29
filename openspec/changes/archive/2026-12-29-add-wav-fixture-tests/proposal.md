## Why

`library.readDuration` 的成功路径（按扩展名分派解码器并换算出时长）与 `audio.LocalSource.Open` 的成功路径（打开文件、解码、返回 streamer/format）目前都没有覆盖：现有音频夹具都是损坏文件或依赖个人本地路径 `MUSIC_TUI_TEST_MP3`，CI 中始终走错误/跳过分支。而 PCM WAV 是最简单的可编程构造格式，可在测试内合成极小有效音频文件。

## What Changes

- 在 `internal/library/library_test.go` 合成最小有效 PCM WAV（44.1kHz、16-bit、单声道、固定采样数），断言 `ParseTrackWithCover` 返回准确时长与 `WAVE` 格式、无标签时标题回退到文件名。
- 在 `internal/audio/source_test.go` 合成相同 WAV，断言 `LocalSource.Open` 成功、返回非 nil streamer、`format.SampleRate` 为 44100、`streamer.Len()` 与写入采样数一致，且 `Close()` 后无泄漏错误；`.wave` 扩展名同样可打开。
- 不改生产代码。

## Impact

- 能力：`library-ingestion` 契约不变，仅补测试；`skip_specs: true`。
- 文件：`internal/library/library_test.go`、`internal/audio/source_test.go`（共享测试辅助函数放各自包内）。
