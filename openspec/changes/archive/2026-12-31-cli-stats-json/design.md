# Design: 曲库统计 JSON 输出

## 结构

```json
{
  "tracks": 3,
  "total_duration_ms": 600000,
  "total_size_bytes": 12345,
  "formats": {"FLAC": 1, "MP3": 2},
  "playlists": 2,
  "history_entries": 1
}
```

字段顺序固定（结构体字段顺序），`formats` 键按字母序（Go encoding/json 对 map 键排序）。未知格式记为 `"Unknown"` 与 `--stats` 文本一致。`playlists` 不含内置 Favorites，与 `--stats` 相同。输出末尾带换行。

## 参数与实现

`runStatsJSON(st, stdout, stderr)` 收集后 `json.MarshalIndent(v, "", "  ")` 输出。`--stats-json` 是布尔模式，加入 `modeCount` 列表及冲突 switch（`--stats-json cannot be combined with other modes`）；与 `--stats` 同时出现时同样因计数 > 1 报错。帮助文本新增一行。
