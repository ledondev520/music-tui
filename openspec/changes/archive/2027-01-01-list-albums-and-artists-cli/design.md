# 设计

## 决策

- **聚合规则**：专辑分组与 TUI `buildTrackGroups` 一致——键为 `strings.ToLower(艺术家)` + `\0` + `strings.ToLower(专辑)`，艺术家取 `DisplayAlbumArtist()`（为空回退 Artist，再回退 `unknown` 本地化？CLI 使用 `未知` 不需要本地化，用 `Unknown Artist` / `Unknown Album` 与现有 CLI 输出 `cliTrackArtist` 的空串风格保持一致：艺术家标签用 `cliTrackArtist` 回退，专辑为空标签空串，与 `--list-tracks` 同口径）。最佳格式按 `library.QualityOf` 选最高成员格式，多首相同时取库顺序首首。
- **默认顺序**：专辑列表沿用 `st.AllTracks()`（已按默认艺术家/年份/专辑/轨号/TITLE 排序）的首次出现顺序，即与 TUI 专辑视图一致；艺术家列表按艺术家标签（大小写不敏感）升序。稳定排序保证同键保持原顺序。
- **查询过滤**：对分组字段列表（专辑：艺术家、专辑；艺术家：艺术家名与成员专辑名去重集合）调用 `library.MatchSubstringTerms`，与 `--list-playlists` 等列表查询语义一致。
- **JSON 字段**：专辑项 `{artist, album, tracks, duration_ms, best_format}`；艺术家项 `{artist, albums, tracks, duration_ms}`。

## 备选方案

- 按曲目级查询再聚合：会导致分组成员数随查询变化，语义不清晰，放弃；过滤作用于分组字段本身。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` 命令行旗标表。
- 变更记录：`CHANGELOG.md`。
