## ADDED Requirements

### Requirement: 歌词导出应用偏移

`--lyrics-export <路径>` 与 `--lyrics-export-json <路径>` SHALL 在输出前应用该曲目保存的 `lyrics_offset`（毫秒，缺失或非法视为 0，范围 ±30000）：文本模式的同步歌词时间戳与 JSON 的每行 `time_ms` SHALL 增加该偏移并把负值钳制为 0，JSON 对象 SHALL 增加 `offset_ms` 字段记录应用的偏移值；纯文本歌词不带时间戳，不受偏移影响；偏移为 0 时输出 SHALL 与未引入偏移前保持一致。

#### Scenario: 正偏移平移时间戳

- **WHEN** 曲目首行时间为 1000ms 且保存的歌词偏移为 +500ms，用户运行 `--lyrics-export`
- **THEN** 首行显示 `[00:01.50]` 且 JSON 的 `offset_ms` 为 500、首行 `time_ms` 为 1500

#### Scenario: 负偏移钳制到零

- **WHEN** 曲目首行时间为 100ms 且偏移为 -500ms
- **THEN** 首行时间戳为 `00:00.00`（JSON `time_ms` 为 0）
