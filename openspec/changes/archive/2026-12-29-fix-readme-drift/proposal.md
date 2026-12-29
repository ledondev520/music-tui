# Proposal

## Why

README 里的功能与依赖描述停留在早期版本，与当前实现不一致：

- 功能表只写“本地 MP3 播放”，但实际支持 MP3 / FLAC / WAV / OGG 四种格式。
- `go.mod` 的标签读取库是 `github.com/dhowden/tag`，`bogem/id3v2` 只用于读内嵌 USLT 歌词，README 写成 id3v2 负责 MP3 标签读取。
- 功能表没有提及歌词（本地 `.lrc` / `.srt` / 内嵌 USLT / 在线来源）、格式偏好、专辑/艺术家分组视图、临时队列与收藏歌单。
- 全屏播放器只写“歌词占位”，实际已有全屏歌词面板与手动浏览/定位。
- 数据存储表缺少歌词缓存目录 `~/.cache/music-tui/lyrics/`。

## What Changes

- 修正 README 的功能特性表、依赖列表与数据存储表，使其与当前代码一致。
- 补充当前已经实现但未列出的功能条目：歌词来源与偏移、多格式支持与格式偏好、分组视图、播放队列、收藏歌单。
- 全屏播放器描述由“歌词占位”改为封面 + 歌词面板 + 手动浏览与定位。
- 不改变任何代码与行为；仅更新用户文档。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

无。README 是用户文档，不改变行为契约。

## Impact

- 仅 `README.md`。
- 不新增依赖，不改代码，无数据库变更。
