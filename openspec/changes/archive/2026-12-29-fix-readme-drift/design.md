# Design

## Context

本次只修正 README 用户文档，不涉及代码或规格行为变更。README 中每一项描述都从当前实现取证后改写，避免再次拍脑袋。

## Goals / Non-Goals

**Goals:**

- README 的功能表、依赖列表、数据存储表与实现一致。
- 补上已实现但缺失的功能条目。

**Non-Goals:**

- 不改代码、测试、CI 与行为规格。
- 不扩写进阶用法（媒体键配置等章节保持原样）。

## Decisions

- **格式支持**：以 `internal/library/formats.go` 的 `SupportedExtensions` 为准（MP3/FLAC/WAV/OGG）。
- **依赖说明**：标签读取以 `internal/library/scanner.go` 实际使用的 `dhowden/tag` 为准；`bogem/id3v2` 注明用于读取内嵌 USLT 歌词。
- **数据存储**：按 `internal/store/db.go` 的 `DataDir` / `CoverCacheDir` / `LyricsCacheDir` 补上歌词缓存目录。
- **歌词与全屏**：按 `lyrics-providers` 规格与 `render_player_full.go` 改写，全屏已含歌词面板而非占位。

## Risks / Trade-offs

- 用户文档与实现仍可能随功能演进漂移；不引入新校验脚本，仅靠 review 与后续 OpenSpec 变更维护。
