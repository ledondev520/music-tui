## Context

`chip8CacheKey(path)` 为 `sha256(path)[:8]`。`cmdToggleChip` 的缓存命中要求 `chipOrigin == track.Path && chipPath != ""`，并在设置修改后清空两者，因此功能层不会错误命中旧参数结果；问题在于磁盘文件名未区分参数。

## Goals / Non-Goals

- Goals：缓存文件名区分参数，避免同曲目不同参数互覆盖。
- Non-Goals：不引入可执行的 `p2chip` 集成测试（环境可能未安装）；不改变默认参数行为。

## Decisions

- 签名改为 `chip8CacheKey(path, extraOpts string)`；输入字符串 `path + "\x00" + extraOpts` 后取 `sha256[:8]`。空 extraOpts 与未设置默认参数（`cmdToggleChip` 追加 `--sf2 nes`）仍与旧 key 不同——旧 key 未持久化跨进程，仅限本次临时目录，无需迁移。
- 备选：保持单参数并在调用处拼接 `path + opts`——可读性差且易漏；否决。

## Risks / Trade-offs

- 低风险：仅影响临时文件名。
