# Proposal: 曲目信息展示文件大小

## Why

用户常需要了解曲目占用空间（例如比较 FLAC 与 MP3 版本）。扫描时已知文件路径，文件大小随手可得，但未持久化；信息浮层目前展示格式、音频属性与路径，却没有文件大小。

## What Changes

- 扫描时记录每个音频文件的大小（字节），写入数据库（迁移 9 新增 `file_size` 列，旧行默认 0）。
- 所有曲目查询（AllTracks、歌单曲目、最近播放、最常播放）返回 `Size`。
- 曲目信息浮层在「格式」行后显示文件大小行，按人类可读单位格式化（`B` / `KB` / `MB` / `GB`，保留一位小数并去掉多余的 `.0`）；大小为 0 时不显示该行。

## Capabilities

- `library-ingestion`: 曲目元数据新增文件大小。
- `library-browsing`: 曲目信息浮层展示文件大小。

## Impact

- 受影响代码：`internal/library/track.go`、`internal/library/scanner.go`、`internal/store/db.go`、`history.go`、`playlist.go`、`internal/tui/render_overlays.go`、`internal/tui/i18n.go`、`README.md`。
- 数据库：追加迁移版本 9。

## Non-Goals

- 不统计整张专辑/歌单总占用。
- 不展示码率（需要时长与容器开销换算，暂不做近似）。
