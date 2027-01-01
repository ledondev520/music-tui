## ADDED Requirements

### Requirement: 批量歌词导出使用本地来源与已保存偏移

批量导出歌词（`--export-all-lyrics`）SHALL 只使用本地歌词来源（与 `--lyrics-export` 相同的相邻文件优先、内嵌 USLT 兜底），SHALL NOT 访问网络或写入在线歌词缓存；导出的同步歌词时间戳 SHALL 应用对应曲目已保存的歌词偏移（与 `--lyrics-export` 相同的 ±30000ms 夹紧规则与不小于零的截断）。纯文本歌词不应用偏移，按原文逐行写出。

#### Scenario: 不触发在线查询

- **WHEN** 曲目没有本地歌词且存在在线来源配置，用户运行 `--export-all-lyrics`
- **THEN** 该曲目被计入 skipped，不发起任何在线请求也不创建缓存文件

#### Scenario: 偏移仅作用于同步歌词

- **WHEN** 同一曲库中一首同步歌词曲目保存了负偏移、另一首纯文本歌词曲目保存了偏移
- **THEN** `.lrc` 时间戳按负偏移前移并夹紧到零，`.txt` 文本不带时间戳且内容不受偏移影响
