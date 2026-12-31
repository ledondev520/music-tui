# Proposal: 曲目信息展示音频属性

## Why

曲库在扫描时已经解码得到采样率、声道数与位深（beep.Format），但只保留了时长，用户无法在曲目信息浮层了解 FLAC / WAV 与 MP3 的音质差异。成熟播放器（cmus、ncmpcpp、foobar2000）都会在曲目属性中展示这些音频参数。

## What Changes

- 扫描器在读取时长时同步记录采样率、声道数与位深，并随曲目写入数据库（schema migration 8）。
- 曲目信息浮层新增「音频 / Audio」字段，格式化为 `44.1 kHz · Stereo · 16-bit` 形式；未知属性（缺失或 0）时不显示该行。
- 曲库读取路径（AllTracks、歌单曲目、最近播放、最常播放）全部填充新字段。

## Capabilities

- `library-ingestion`: 元数据新增音频属性。
- `library-browsing`: 曲目信息浮层展示音频属性。

## Impact

- 受影响代码：`internal/library/scanner.go`、`internal/library/track.go`、`internal/store/db.go`、`internal/store/history.go`、`internal/store/playlist.go`、`internal/tui/render_overlays.go`、`internal/tui/i18n.go`。
- 数据库：追加迁移版本 8，旧库打开时自动添加三列，已有行默认 0（浮层不显示）。

## Non-Goals

- 不显示码率（MP3 VBR 需额外解析帧头，且需文件大小，渲染期不做 I/O）。
- 不改变同步的 mtime 判定；旧曲目在文件改动后重新扫描即可补齐属性。
