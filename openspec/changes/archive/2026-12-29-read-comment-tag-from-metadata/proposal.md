## Why

曲库扫描读取标签时，把内嵌歌词（ID3 USLT / Vorbis LYRICS）错误地写入了曲目的 `Comment` 字段，导致曲目信息浮层里的“注释”显示整段歌词，而音频文件真正的注释标签（ID3 COMM / Vorbis COMMENT / MP4 ©cmt）从未被读取。这是多格式元数据改造时引入的回归：早期 MP3 扫描读取的是 COMM 帧。

## What Changes

- 扫描曲目时 `Comment` 改为读取音频标签的注释字段，不再用内嵌歌词填充；内嵌歌词仍由歌词加载器按原有优先级处理。

## Capabilities

- `library-ingestion`（修改）

## Impact

- 影响 `internal/library/scanner.go` 与 `library-ingestion` 规格；数据库结构与已有记录格式不变，重新同步（mtime 变化或强制重扫）后注释字段会刷新为真实注释。

## Non-Goals

- 不改变内嵌歌词的读取来源与优先级。
- 不新增注释字段的编辑或显示改动。
