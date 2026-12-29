## Why

- `internal/library/ParseTrackWithCover` 仅测试了无标签降级路径（46% 覆盖）：成功读取标签、封面写入缓存与清空 CoverArt、`coverCacheDir == ""` 不写盘等核心分支未测。
- `internal/lyrics/loadUSLT`（内嵌 USLT 歌词）仅测试了非 MP3 与缺失文件，尚未覆盖从真实 MP3 ID3v2 标签读回歌词的成功路径。

## What Changes

- 在 `internal/library/library_test.go` 使用现有依赖 `github.com/bogem/id3v2/v2` 在临时目录写入带标题/艺术家/专辑/年份/曲目号/USLT/APIC 的 MP3 标签，覆盖 `ParseTrackWithCover` 的标签读取与封面缓存行为（写入 `<cache>/<sha256[:8]>.jpg`、`CoverArt` 清空、`CoverPath` 设置、第二次解析复用同一 ID）。
- 在 `internal/lyrics/lrc_test.go` 用同一依赖构造带 USLT 的 MP3，断言 `LocalLRCProvider.Fetch` 在无外部 .lrc/.srt 时返回静态 USLT 行。
- 不改生产代码。

## Impact

- 能力：`library-ingestion`、`lyrics-providers` 契约不变，仅补测试；`skip_specs: true`。
- 文件：`internal/library/library_test.go`、`internal/lyrics/lrc_test.go`。
