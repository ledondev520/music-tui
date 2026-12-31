# Design: 歌词偏移命令行管理

## 持久化格式

偏移值与 TUI 一致：设置键 `lyrics_offset.<trackID>`，值为毫秒整数字符串，有效范围 ±30000。命令写入前夹紧到该范围。

## 参数

- `--lyrics-offset <path>` 需要 `--offset-ms <int>`（可为负，0 表示重置为 0）；`--offset-ms` 单独出现报错退出 2。
- `--clear-lyrics-offsets` 为布尔开关。两者均计入 `modeCount` 实现互斥。
- 路径按 `filepath.Clean` 匹配曲库 `tracks.path`；找不到时输出 `music-tui: no track with path: <path>` 并退出 1。

## 存储

`Store.ClearSettingsWithPrefix(prefix string) (int, error)` 用 `DELETE FROM settings WHERE key LIKE ? ESCAPE '\'` 并计数受影响行；前缀中的 `%`、`_` 转义，避免把 `lyrics_offset.` 里的 `_` 当通配符。
