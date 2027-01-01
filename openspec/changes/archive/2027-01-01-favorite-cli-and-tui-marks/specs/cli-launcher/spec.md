## ADDED Requirements

### Requirement: 收藏修改命令行模式

命令行 SHALL 支持 `--favorite <路径>`（可重复）把曲库曲目加入内置收藏歌单、`--unfavorite <路径>`（可重复）把曲目移出收藏歌单、`--clear-favorites` 清空收藏歌单曲目；三者 SHALL 支持 `--dry-run` 预览（`Would favorite N tracks` / `Would unfavorite N tracks` / `Would clear N favorites`），实际执行打印 `Favorited N tracks` / `Unfavorited N tracks` / `Cleared N favorites`；路径不在曲库时报错退出 1。新旗标 SHALL 归入 `--help` 的 Playlists 分组并与其他模式互斥。

#### Scenario: 收藏与取消收藏

- **WHEN** 曲库含 A、B 两首曲目，用户运行 `music-tui --favorite /music/a.mp3 /music/a.mp3`
- **THEN** 输出 `Favorited 1 tracks`，收藏仅含 A
- **AND** 再运行 `music-tui --unfavorite /music/a.mp3` 输出 `Unfavorited 1 tracks`，收藏为空

#### Scenario: 预览与清空

- **WHEN** 收藏含 2 首曲目，用户运行 `music-tui --clear-favorites --dry-run`
- **THEN** 输出 `Would clear 2 favorites` 且收藏不变
- **AND** 不带 `--dry-run` 时输出 `Cleared 2 favorites` 且收藏为空

### Requirement: 收藏列表命令行模式

命令行 SHALL 支持 `--list-favorites` 与 `--list-favorites-json` 列出内置收藏歌单曲目，文本 / JSON 结构与 `--playlist-tracks[-json]` 相同并支持 `--query` / `--sort-by` / `--limit`。收藏歌单为空或尚未创建时 SHALL 输出空结果并以退出码 0 结束，而不是报错。

#### Scenario: 空收藏列出

- **WHEN** 全新数据库没有任何收藏，用户运行 `music-tui --list-favorites-json`
- **THEN** 输出 `[]` 且退出码为 0

#### Scenario: 过滤收藏列表

- **WHEN** 收藏含匹配与不匹配查询的两首曲目，用户运行 `music-tui --list-favorites --query <查询>`
- **THEN** 只列出匹配的收藏曲目
