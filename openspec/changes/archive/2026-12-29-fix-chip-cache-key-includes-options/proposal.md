## Why

`chip8CacheKey` 的注释写明「derived from path and options」，实现却只哈希 `path`。用户在设置中修改 p2chip 参数（例如从 `--sf2 nes` 改为 `--sf2 gameboy`）后：

- `settingsCommitField` 清空了 `chipPath/chipOrigin`，但临时目录中旧参数的转换文件仍按同一文件名存在；`cmdToggleChip` 的缓存命中判断只比较 `chipOrigin/chipPath`，本曲目第一次会重新转换并覆盖同名输出——行为上一致；
- 但若用户在转换完成后切到另一首曲目再切回，或参数修改后 `cmdToggleChip` 因 `chipOrigin` 被清空不得不重新转换——这一点没问题；
- 真正的问题在于同一进程内不同参数对同一曲目先后转换时输出文件同名，后一次覆盖前一次；若此时有 `CrossfadeTo` 正在读取旧文件（或后台陈旧转换返回并写入 `chipPath`），会出现「参数已变但播放的是旧参数产物」的竞态；同时两个不同参数并发转换会互相覆盖。

## What Changes

- `chip8CacheKey(path, extraOpts string)` 把 p2chip 额外参数也纳入哈希输入，使不同参数的产物使用不同缓存文件，不再互相覆盖。
- 调用点更新：`cmdToggleChip` 传入 `a.chip8Options`。
- 新增测试：不同选项产生不同 key、空选项与默认等效、同输入稳定。
- 更新 `audio-effects` 规格「8-bit 转换缓存」说明缓存键区分参数。

## Capabilities

- `audio-effects`：转换缓存按曲目与参数区分。

## Impact

- 文件：`internal/tui/actions_chip.go`、`internal/tui/actions_playlist_test.go`（已有 `chip8CacheKey` 测试）、`openspec/specs/audio-effects/spec.md`（通过 delta）。
- 不受影响：临时目录清理、p2chip 参数拼接、缓存命中判断（仍以 `chipOrigin+chipPath` 为准）。
