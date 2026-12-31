# Design: 补全 --dedupe-all-playlists 测试

## 决策

- 测试夹具复用 `seedPlaylistCLIStore`，额外插入同曲 FLAC 版本（路径 `/m/flac.flac`，标题/艺术家/专辑与 `a` 相同）以验证保留最高音质；断言逐歌单行与汇总行完全匹配，再运行第二次验证无重复时不改写任何歌单。
