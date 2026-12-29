## Context

`internal/audio` 的播放路径依赖 beep 全局 speaker 与 ALSA 设备，CI 无设备，无法直接覆盖。纯逻辑函数与 `LocalSource.Open` 的错误分支不触碰 speaker，可以在任意环境稳定运行。

## Goals / Non-Goals

- Goals：覆盖不依赖硬件的音频纯逻辑与源校验；测试零 sleep、零外部文件。
- Non-Goals：不引入 fake speaker；不改变播放器状态机；不测试真实解码成功路径（需 fixture 音频，已由 `MUSIC_TUI_TEST_MP3` 集成测试覆盖）。

## Decisions

- `retroProcessor.Stream` 用一个内存 `beep.Streamer` 桩（只填充固定方块/斜坡样本）驱动，断言旁路时样本不变、开启时输出为阶梯且相邻台阶间隔符合 `holdLen`。
- `LocalSource.Open` 用 `t.TempDir()` 创建空 `.mp3` 等文件触发解码错误，断言错误包含路径且返回 nil streamer。
- 仅使用 `testing` 标准库，不新增依赖。

## Risks / Trade-offs

- 低风险：只新增测试文件。
