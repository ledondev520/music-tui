# Design: 命令行报告曲库内重复曲目

## 关键决策

- **身份规则与 `dedupePlaylistTracks` 一致**：`strings.ToLower(tr.DisplayArtist()) + "\x00" + strings.ToLower(tr.Album) + "\x00" + strings.ToLower(tr.DisplayTitle())`。为了避免两处漂移，抽出 `library.DuplicateIdentity(tr Track) string` 放在 `internal/library`，CLI 歌单去重与重复报告共用（`dedupePlaylistTracks` 改为调用）。注意 `DisplayArtist()` 与 `dedupePlaylistTracks` 原先使用的 `DisplayArtist()` 一致（原代码就是 `tracks[i].DisplayArtist()`）。
- **排序**：组按 `(sortArtist, album, title)` 小写升序，空值按空串；组内曲目保持 `AllTracks()` 默认库顺序。
- **best_format**：用 `library.QualityOf` 比较，最高者格式字符串通过 `jsonTrackFormat` 风格（未知 `Unknown`）；同音质保留先出现者。
- **文本输出字段清洗**：artist/album/title 使用 `library.SanitizeDisplayText`，保留原始大小写（便于用户识别），组排序按小写。

## 备选方案

- `--stats-json` 增加 duplicate 字段：会让统计模式变慢且破坏既有输出契约，放弃。
