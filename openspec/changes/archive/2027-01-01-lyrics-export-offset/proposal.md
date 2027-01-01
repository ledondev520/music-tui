# lyrics-export-offset

## 为什么

`--lyrics-export` 导出的歌词时间戳是原始时间，与 TUI 播放时应用了 `lyrics_offset` 的显示时间不一致；用户导出带偏移的 LRC 用于外部播放器或校对时需要手工换算。

## 改什么

- `--lyrics-export <路径>` 与 `--lyrics-export-json <路径>` 自动应用该曲目已保存的 `lyrics_offset.<trackID>`（毫秒，缺失视为 0）：文本模式的同步歌词时间戳加上偏移（负值钳制到 0），JSON 的每行 `time_ms` 同样加偏移并钳制；新增 `offset_ms` 字段记录实际应用值。偏移为 0 时输出与现有行为逐字节一致。
- 帮助文本（`--lyrics-export-json` 说明）与 README 行补充偏移说明。

## 不做

- 不改变本地歌词文件的解析逻辑；纯文本歌词仍不带时间戳。
