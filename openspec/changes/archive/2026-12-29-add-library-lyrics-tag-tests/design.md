## Context

`bogem/id3v2/v2` 已在 `internal/lyrics` 生产代码中使用，可直接在测试中构造规范的 ID3v2 文件（带 MP3 帧伪数据即可被 `dhowden/tag` 与 `loadUSLT` 解析）。

## Goals / Non-Goals

- Goals：覆盖标签成功读取与封面缓存写入/清空逻辑、USLT 成功回读。
- Non-Goals：不构造可解码的完整音频流（时长断言保持 0）；不修改生产分支。

## Decisions

- 使用 `id3v2.NewEmptyTag()` + `SetTitle/SetArtist/SetAlbum/SetYear/SetTrack/SetGenre/AddFrame` + `WriteTo`，随后追加若干字节模拟 MP3 负载，使 `readDuration` 安全返回 0 而不影响标签解析。
- 测试断言 CoverPath 文件名与 `sha256(path)[:8]` 派生规则一致（稳定契约，不依赖实现细节）。

## Risks / Trade-offs

- 低风险：只新增测试。
